//go:build windows

package localfs

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/disintegration/imaging"
	"golang.org/x/sys/windows"
)

// Windows Explorer's thumbnail provider (IShellItemImageFactory). It previews
// formats Go can't decode: HEIC (with the HEIF extension installed), camera RAW
// files and videos, using whatever codecs Windows has.

var (
	shell32                         = windows.NewLazySystemDLL("shell32.dll")
	gdi32                           = windows.NewLazySystemDLL("gdi32.dll")
	user32                          = windows.NewLazySystemDLL("user32.dll")
	procSHCreateItemFromParsingName = shell32.NewProc("SHCreateItemFromParsingName")
	procGetObjectW                  = gdi32.NewProc("GetObjectW")
	procGetDIBits                   = gdi32.NewProc("GetDIBits")
	procDeleteObject                = gdi32.NewProc("DeleteObject")
	procGetDC                       = user32.NewProc("GetDC")
	procReleaseDC                   = user32.NewProc("ReleaseDC")

	iidShellItemImageFactory = windows.GUID{Data1: 0xbcc18b79, Data2: 0xba16, Data3: 0x442f, Data4: [8]byte{0x80, 0xc4, 0x8a, 0x59, 0xc3, 0x0c, 0x46, 0x3b}}
)

const (
	siigbfBiggerSizeOK  = 0x1
	siigbfThumbnailOnly = 0x8
)

// Thumbnail providers are third-party code (video codec packs, camera RAW
// plug-ins...) loaded into whichever process asks for a thumbnail, and a buggy
// one can crash it. So thumbnails are made by helper copies of this program
// ("DropboxUploader.exe --thumbnail-worker"): if a provider crashes or hangs,
// only the helper dies, that file just shows an icon, and a new helper starts.

const (
	helperCount   = 2
	helperTimeout = 30 * time.Second
)

type helper struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
}

type helperSlot struct{ h *helper }

var (
	helpers = func() chan *helperSlot {
		ch := make(chan *helperSlot, helperCount)
		for i := 0; i < helperCount; i++ {
			ch <- &helperSlot{}
		}
		return ch
	}()
	badMu sync.Mutex
	bad   = map[string]bool{} // files that crashed or hung a helper (this session)
)

func shellThumbnailAvailable() bool { return true }

// shellThumb asks a helper process for the thumbnail of path.
func shellThumb(path string, size int) (image.Image, error) {
	badMu.Lock()
	skip := bad[path]
	badMu.Unlock()
	if skip {
		return nil, errors.New("no thumbnail (provider failed earlier)")
	}
	slot := <-helpers
	defer func() { helpers <- slot }()
	if slot.h == nil {
		h, err := startHelper()
		if err != nil {
			return nil, err
		}
		slot.h = h
	}
	b, err := slot.h.request(path, size)
	if err == errHelperDied {
		log.Printf("thumbnail helper failed on %q; restarting it", path)
		slot.h.kill()
		slot.h = nil
		badMu.Lock()
		bad[path] = true
		badMu.Unlock()
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return jpeg.Decode(bytes.NewReader(b))
}

var errHelperDied = errors.New("thumbnail helper crashed or hung")

func startHelper() (*helper, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(exe, WorkerArg)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &helper{cmd: cmd, in: in, out: bufio.NewReader(out)}, nil
}

func (h *helper) kill() {
	_ = h.in.Close()
	_ = h.cmd.Process.Kill()
	go h.cmd.Wait()
}

// request sends "size<TAB>path" and reads "OK <n>" + n JPEG bytes, or "ERR <msg>".
func (h *helper) request(path string, size int) ([]byte, error) {
	type result struct {
		b   []byte
		err error
	}
	done := make(chan result, 1)
	go func() {
		if _, err := fmt.Fprintf(h.in, "%d\t%s\n", size, path); err != nil {
			done <- result{err: errHelperDied}
			return
		}
		line, err := h.out.ReadString('\n')
		if err != nil {
			done <- result{err: errHelperDied}
			return
		}
		line = strings.TrimSpace(line)
		if msg, ok := strings.CutPrefix(line, "ERR "); ok {
			done <- result{err: errors.New(msg)}
			return
		}
		n, err := strconv.Atoi(strings.TrimPrefix(line, "OK "))
		if err != nil || n <= 0 || n > 16<<20 {
			done <- result{err: errHelperDied}
			return
		}
		b := make([]byte, n)
		if _, err := io.ReadFull(h.out, b); err != nil {
			done <- result{err: errHelperDied}
			return
		}
		done <- result{b: b}
	}()
	select {
	case r := <-done:
		return r.b, r.err
	case <-time.After(helperTimeout):
		return nil, errHelperDied
	}
}

// RunThumbnailWorker is the helper process: it answers thumbnail requests on
// stdin/stdout until the main app closes the pipe.
func RunThumbnailWorker() {
	runtime.LockOSThread()
	_ = windows.SetPriorityClass(windows.CurrentProcess(), windows.BELOW_NORMAL_PRIORITY_CLASS)
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil {
		var errno syscall.Errno
		if !errors.As(err, &errno) || errno != 1 { // S_FALSE (already initialised) is fine
			return
		}
	}
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			return
		}
		sizeStr, path, ok := strings.Cut(strings.TrimRight(line, "\r\n"), "\t")
		size, _ := strconv.Atoi(sizeStr)
		if !ok || size <= 0 {
			fmt.Fprintf(out, "ERR bad request\n")
			out.Flush()
			continue
		}
		var buf bytes.Buffer
		img, err := shellThumbOnThread(path, size)
		if err == nil {
			err = jpeg.Encode(&buf, imaging.Fit(img, size, size, imaging.Linear), &jpeg.Options{Quality: 80})
		}
		if err != nil {
			fmt.Fprintf(out, "ERR %s\n", strings.ReplaceAll(err.Error(), "\n", " "))
		} else {
			fmt.Fprintf(out, "OK %d\n", buf.Len())
			out.Write(buf.Bytes())
		}
		out.Flush()
	}
}

func shellThumbOnThread(path string, size int) (image.Image, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	var factory unsafe.Pointer // COM object; its first word points to the vtable
	hr, _, _ := procSHCreateItemFromParsingName.Call(
		uintptr(unsafe.Pointer(p)), 0,
		uintptr(unsafe.Pointer(&iidShellItemImageFactory)),
		uintptr(unsafe.Pointer(&factory)))
	if hr != 0 || factory == nil {
		return nil, fmt.Errorf("SHCreateItemFromParsingName: 0x%x", hr)
	}
	vtbl := *(**[4]uintptr)(factory)
	defer syscall.SyscallN(vtbl[2], uintptr(factory)) // Release

	// GetImage(SIZE size, SIIGBF flags, HBITMAP *phbm). The 8-byte SIZE struct is passed by
	// value: packed into one register on 64-bit Windows, as two stack words on 32-bit.
	var hbmp windows.Handle
	args := []uintptr{uintptr(factory)}
	if unsafe.Sizeof(uintptr(0)) == 8 {
		args = append(args, uintptr(uint64(uint32(size))|uint64(uint32(size))<<32))
	} else {
		args = append(args, uintptr(size), uintptr(size))
	}
	args = append(args, siigbfBiggerSizeOK|siigbfThumbnailOnly, uintptr(unsafe.Pointer(&hbmp)))
	hr, _, _ = syscall.SyscallN(vtbl[3], args...)
	if hr != 0 || hbmp == 0 {
		return nil, fmt.Errorf("GetImage: 0x%x", hr)
	}
	defer procDeleteObject.Call(uintptr(hbmp))
	return hbitmapToImage(hbmp)
}

type bitmap struct {
	Type       int32
	Width      int32
	Height     int32
	WidthBytes int32
	Planes     uint16
	BitsPixel  uint16
	Bits       uintptr
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

func hbitmapToImage(hbmp windows.Handle) (image.Image, error) {
	var bm bitmap
	if r, _, _ := procGetObjectW.Call(uintptr(hbmp), unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm))); r == 0 {
		return nil, errors.New("GetObject failed")
	}
	w, h := int(bm.Width), int(bm.Height)
	if w <= 0 || h <= 0 || w > 4096 || h > 4096 {
		return nil, errors.New("bad bitmap size")
	}
	hdr := bitmapInfoHeader{Size: uint32(unsafe.Sizeof(bitmapInfoHeader{})), Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	// BITMAPINFO = header + one RGBQUAD; reserve extra room to be safe.
	info := make([]byte, unsafe.Sizeof(hdr)+16)
	*(*bitmapInfoHeader)(unsafe.Pointer(&info[0])) = hdr
	pix := make([]byte, w*h*4)
	hdc, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, hdc)
	if r, _, _ := procGetDIBits.Call(hdc, uintptr(hbmp), 0, uintptr(h), uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&info[0])), 0); r == 0 {
		return nil, errors.New("GetDIBits failed")
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		b, g, r := pix[i*4], pix[i*4+1], pix[i*4+2]
		img.SetRGBA(i%w, i/w, color.RGBA{R: r, G: g, B: b, A: 255})
	}
	return img, nil
}
