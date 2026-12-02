package main

import (
	"embed"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"dropboxuploader/internal/config"
	"dropboxuploader/internal/i18n"
	"dropboxuploader/internal/localfs"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if len(os.Args) > 1 && os.Args[1] == localfs.WorkerArg {
		localfs.RunThumbnailWorker()
		return
	}

	// If the app ever crashes, Go writes the reason here (Help: "Open log folder").
	if f, err := os.OpenFile(filepath.Join(config.DataDir(), "crash.txt"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		fmt.Fprintf(f, "\n--- %s Dropbox Uploader %s started\n", time.Now().Format(time.RFC3339), version)
		_ = debug.SetCrashOutput(f, debug.CrashOptions{})
		f.Close() // SetCrashOutput keeps its own duplicate of the file
	}

	logPath := filepath.Join(config.DataDir(), "log.txt")
	rotateLog(logPath)
	if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		// The file goes first: a Windows GUI app has no valid stderr, and MultiWriter
		// stops at the first writer that fails, which left log.txt empty.
		log.SetOutput(io.MultiWriter(f, os.Stderr))
		defer f.Close()
	}
	log.Printf("Dropbox Uploader %s starting", version)

	app := NewApp()
	cfg := app.cfg.Get()
	width, height := 1280, 820
	if cfg.WindowW >= 1000 && cfg.WindowH >= 650 {
		width, height = cfg.WindowW, cfg.WindowH
	}

	err := wails.Run(&options.App{
		Title:     "Dropbox Uploader",
		Width:     width,
		Height:    height,
		MinWidth:  1000,
		MinHeight: 650,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: app.media,
		},
		BackgroundColour: &options.RGBA{R: 247, G: 248, B: 250, A: 255},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
		},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               "c7b1f3a2-5d0e-4c55-9a51-dropbox-uploader",
			OnSecondInstanceLaunch: app.secondInstance,
		},
		OnStartup:     app.startup,
		OnBeforeClose: app.beforeClose,
		OnShutdown:    app.shutdown,
		Logger:        logger.NewFileLogger(filepath.Join(config.DataDir(), "wails.log")),
		Bind:          []interface{}{app},
		Windows: &windows.Options{
			Theme:    windows.Light,
			Messages: webviewMessages(cfg.Lang),
			// The installer finds the open window by this class to ask it to close.
			WindowClassName: "DropboxUploaderWindow",
		},
	})
	if err != nil {
		log.Printf("error: %v", err)
	}
}

// webviewMessages translates the dialogs Wails shows about WebView2.
func webviewMessages(lang string) *windows.Messages {
	m := windows.DefaultMessages()
	m.InstallationRequired = i18n.T(lang, "wv.required")
	m.UpdateRequired = i18n.T(lang, "wv.update")
	m.MissingRequirements = i18n.T(lang, "wv.missing")
	m.Webview2NotInstalled = i18n.T(lang, "wv.notInstalled")
	m.Error = i18n.T(lang, "wv.error")
	m.FailedToInstall = i18n.T(lang, "wv.failed")
	m.DownloadPage = i18n.T(lang, "wv.download")
	m.PressOKToInstall = i18n.T(lang, "wv.pressOK")
	m.ContactAdmin = i18n.T(lang, "wv.admin")
	m.WebView2ProcessCrash = i18n.T(lang, "wv.crash")
	return m
}

// rotateLog keeps the log file from growing forever.
func rotateLog(p string) {
	if st, err := os.Stat(p); err == nil && st.Size() > 5<<20 {
		_ = os.Rename(p, p+".old")
	}
}
