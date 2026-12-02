// Package media serves thumbnails and local files to the app window through
// Wails' asset server (no network port is opened).
package media

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"dropboxuploader/internal/dbx"
	"dropboxuploader/internal/localfs"
)

type Handler struct {
	Thumbs *localfs.Thumbnailer
	Client func() *dbx.Client

	mu       sync.Mutex
	dbxCache map[string][]byte
	dbxOrder []string
	dbxSem   chan struct{}
}

func New(thumbs *localfs.Thumbnailer, client func() *dbx.Client) *Handler {
	return &Handler{Thumbs: thumbs, Client: client, dbxCache: map[string][]byte{}, dbxSem: make(chan struct{}, 4)}
}

// On Windows, Wails keeps a whole response in memory before handing it to WebView2,
// so local files are served in pieces: a video element asks for "bytes=0-" (the
// rest of a file that can be many GB) and would otherwise exhaust memory and crash
// the app. Media elements simply ask for the next piece as they need it.
var (
	maxRange    int64 = 8 << 20  // largest piece of a file sent per request
	maxWholeGet int64 = 64 << 20 // a request without Range gets the whole file up to this size
)

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Wails runs this on its own goroutine with no recover: a panic in an image
	// decoder would otherwise close the whole app.
	defer func() {
		if v := recover(); v != nil {
			log.Printf("media %s: panic: %v", r.URL.RequestURI(), v)
			http.Error(w, "error", http.StatusInternalServerError)
		}
	}()
	p := r.URL.Query().Get("p")
	switch r.URL.Path {
	case "/local/thumb":
		b, err := h.Thumbs.Thumb(p)
		if err != nil {
			http.Error(w, "no preview", http.StatusNotFound)
			return
		}
		writeJPEG(w, b)
	case "/local/file":
		// Full file for the preview overlay; ServeContent supports Range requests for video seeking.
		f, err := os.Open(p)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil || st.IsDir() {
			http.NotFound(w, r)
			return
		}
		if rg, ok := limitRange(r.Header.Get("Range"), st.Size()); ok {
			r.Header.Set("Range", rg)
		}
		http.ServeContent(w, r, st.Name(), st.ModTime(), f)
	case "/dropbox/thumb":
		b, err := h.dropboxThumb(r.Context(), p)
		if err != nil {
			http.Error(w, "no preview", http.StatusNotFound)
			return
		}
		writeJPEG(w, b)
	default:
		http.NotFound(w, r)
	}
}

func writeJPEG(w http.ResponseWriter, b []byte) {
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "max-age=3600")
	_, _ = w.Write(b)
}

func (h *Handler) dropboxThumb(ctx context.Context, path string) ([]byte, error) {
	h.mu.Lock()
	if b, ok := h.dbxCache[path]; ok {
		h.mu.Unlock()
		return b, nil
	}
	h.mu.Unlock()
	c := h.Client()
	if c == nil {
		return nil, dbx.ErrNotLoggedIn
	}
	select {
	case h.dbxSem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-h.dbxSem }()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	b, err := c.Thumbnail(ctx, path)
	if err != nil {
		return nil, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.dbxCache[path] = b
	h.dbxOrder = append(h.dbxOrder, path)
	if len(h.dbxOrder) > 1000 {
		delete(h.dbxCache, h.dbxOrder[0])
		h.dbxOrder = h.dbxOrder[1:]
	}
	return b, nil
}

// limitRange rewrites a Range header (or its absence, for big files) so that at
// most maxRange bytes are sent. ok=false leaves the request unchanged.
func limitRange(h string, size int64) (string, bool) {
	if size <= 0 {
		return "", false
	}
	if h == "" {
		if size <= maxWholeGet {
			return "", false
		}
		return fmt.Sprintf("bytes=0-%d", min(size, maxRange)-1), true
	}
	spec, found := strings.CutPrefix(strings.TrimSpace(h), "bytes=")
	if !found {
		return "", false
	}
	spec, _, _ = strings.Cut(spec, ",") // only the first of several ranges
	a, b, found := strings.Cut(strings.TrimSpace(spec), "-")
	if !found {
		return "", false
	}
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if a == "" { // last N bytes
		n, err := strconv.ParseInt(b, 10, 64)
		if err != nil || n <= 0 {
			return "", false
		}
		n = min(n, maxRange, size)
		return fmt.Sprintf("bytes=%d-%d", size-n, size-1), true
	}
	start, err := strconv.ParseInt(a, 10, 64)
	if err != nil || start < 0 || start >= size {
		return "", false // let ServeContent answer 416
	}
	end := size - 1
	if b != "" {
		if e, err := strconv.ParseInt(b, 10, 64); err == nil && e < end {
			end = e
		}
	}
	if end < start {
		return "", false
	}
	end = min(end, start+maxRange-1)
	return fmt.Sprintf("bytes=%d-%d", start, end), true
}
