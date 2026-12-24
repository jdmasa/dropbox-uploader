package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"dropboxuploader/internal/config"
	"dropboxuploader/internal/dbx"
	"dropboxuploader/internal/i18n"
	"dropboxuploader/internal/localfs"
	"dropboxuploader/internal/media"
	"dropboxuploader/internal/sysutil"
	"dropboxuploader/internal/update"
	"dropboxuploader/internal/uploader"
)

// Set at build time: -ldflags "-X main.dropboxAppKey=xxxx -X main.version=1.2.3"
var (
	dropboxAppKey = ""
	version       = "dev"
)

// App holds the application state; its exported methods are callable from the UI.
type App struct {
	ctx    context.Context
	cfg    *config.Store
	thumbs *localfs.Thumbnailer
	media  *media.Handler
	queue  *uploader.Manager

	mu            sync.Mutex
	client        *dbx.Client
	cancelConnect context.CancelFunc
	notify        bool // system notifications available (Windows 10+)
}

func NewApp() *App {
	a := &App{cfg: config.Load()}
	a.thumbs = localfs.NewThumbnailer(filepath.Join(config.DataDir(), "thumbs"))
	a.media = media.New(a.thumbs, a.dropbox)
	cfg := a.cfg.Get()
	a.queue = uploader.New(nil, uploader.Options{
		Workers:   cfg.Workers,
		StatePath: filepath.Join(config.DataDir(), "queue.json"),
		Emit: func(event string, data any) {
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, event, data)
			}
		},
		OnBusy:    sysutil.KeepAwake,
		OnAllDone: a.allDone,
	})
	if key := a.appKey(); key != "" && cfg.RefreshToken != "" {
		a.setClient(dbx.New(dbx.NewTokens(key, cfg.RefreshToken)))
	}
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if sysutil.ToastsSupported() {
		a.notify = runtime.InitializeNotifications(ctx) == nil
	}
	a.queue.Start()
}

// beforeClose asks for confirmation while uploads are running. Returning true keeps the window open.
func (a *App) beforeClose(ctx context.Context) bool {
	if w, h := runtime.WindowGetSize(ctx); w > 0 && h > 0 && !runtime.WindowIsMaximised(ctx) {
		_ = a.cfg.Update(func(c *config.Config) { c.WindowW, c.WindowH = w, h })
	}
	if !a.queue.Busy() {
		return false
	}
	lang := a.lang()
	yes, no := i18n.T(lang, "yes"), i18n.T(lang, "no")
	choice, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
		Type:          runtime.QuestionDialog,
		Title:         i18n.T(lang, "close.title"),
		Message:       i18n.T(lang, "close.message"),
		Buttons:       []string{yes, no},
		DefaultButton: no,
		CancelButton:  no,
	})
	// On Windows the system buttons always answer "Yes"/"No".
	return err == nil && choice != yes && choice != "Yes" && choice != "Ok"
}

// secondInstance brings the existing window to the front when the app is opened twice.
func (a *App) secondInstance(options.SecondInstanceData) {
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowShow(a.ctx)
}

func (a *App) shutdown(ctx context.Context) {
	a.queue.Close()
	sysutil.KeepAwake(false)
	if a.notify {
		runtime.CleanupNotifications(ctx)
	}
}

func (a *App) lang() string {
	if l := a.cfg.Get().Lang; i18n.Valid(l) {
		return l
	}
	return i18n.Default
}

func (a *App) appKey() string {
	if k := strings.TrimSpace(a.cfg.Get().AppKey); k != "" {
		return k
	}
	return dropboxAppKey
}

func (a *App) dropbox() *dbx.Client {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.client
}

func (a *App) setClient(c *dbx.Client) {
	a.mu.Lock()
	a.client = c
	a.mu.Unlock()
	if c == nil {
		a.queue.SetAPI(nil)
	} else {
		a.queue.SetAPI(c)
	}
}

func (a *App) allDone(s uploader.RunStats) {
	if a.ctx == nil {
		return
	}
	runtime.EventsEmit(a.ctx, "queue:alldone", s)
	lang := a.lang()
	body := i18n.T(lang, "notify.done", s.Done)
	if s.Skipped > 0 {
		body += i18n.T(lang, "notify.skip", s.Skipped)
	}
	if s.Failed > 0 {
		body += i18n.T(lang, "notify.fail", s.Failed)
	}
	if !a.notify {
		return
	}
	_ = runtime.SendNotification(a.ctx, runtime.NotificationOptions{
		ID:    fmt.Sprintf("done-%d", time.Now().Unix()),
		Title: "Dropbox Uploader",
		Body:  body,
	})
}

// ---- State & login ----

type State struct {
	Lang         string `json:"lang"`
	Connected    bool   `json:"connected"`
	NeedsAppKey  bool   `json:"needsAppKey"`
	AccountName  string `json:"accountName"`
	AccountEmail string `json:"accountEmail"`
	Workers      int    `json:"workers"`
	ViewMode     string `json:"viewMode"`
	DbxViewMode  string `json:"dbxViewMode"`
	LastLocal    string `json:"lastLocal"`
	LastDropbox  string `json:"lastDropbox"`
	Version      string `json:"version"`
	Platform     string `json:"platform"`
	RedirectURI  string `json:"redirectUri"`
}

func (a *App) GetState() State {
	c := a.cfg.Get()
	return State{
		Lang:         a.lang(),
		Connected:    a.dropbox() != nil,
		NeedsAppKey:  a.appKey() == "",
		AccountName:  c.AccountName,
		AccountEmail: c.AccountEmail,
		Workers:      c.Workers,
		ViewMode:     c.ViewMode,
		DbxViewMode:  c.DbxViewMode,
		LastLocal:    c.LastLocal,
		LastDropbox:  c.LastDropbox,
		Version:      version,
		Platform:     goruntime.GOOS,
		RedirectURI:  dbx.RedirectURI,
	}
}

// SetAppKey stores the Dropbox App Console key (only needed when not built in).
func (a *App) SetAppKey(key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return errors.New("err.appKeyEmpty")
	}
	return a.cfg.Update(func(c *config.Config) { c.AppKey = key })
}

// SetLanguage stores the UI language ("ca", "es" or "en").
func (a *App) SetLanguage(lang string) {
	if i18n.Valid(lang) {
		_ = a.cfg.Update(func(c *config.Config) { c.Lang = lang })
	}
}

// Connect opens Dropbox's sign-in page in the browser and waits for the user to allow access.
func (a *App) Connect() (State, error) {
	key := a.appKey()
	if key == "" {
		return a.GetState(), errors.New("err.appKeyMissing")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Minute)
	defer cancel()
	a.mu.Lock()
	a.cancelConnect = cancel
	a.mu.Unlock()
	refresh, err := dbx.Login(ctx, key, a.lang(), a.cfg.Get().ForceLogin, func(u string) { runtime.BrowserOpenURL(a.ctx, u) })
	if errors.Is(err, context.Canceled) {
		return a.GetState(), errors.New("err.signinCancelled")
	}
	if err != nil {
		log.Printf("login: %v", err)
		return a.GetState(), err
	}
	client := dbx.New(dbx.NewTokens(key, refresh))
	acct, err := client.CurrentAccount(ctx)
	if err != nil {
		return a.GetState(), err
	}
	if err := a.cfg.Update(func(c *config.Config) {
		c.RefreshToken = refresh
		c.ForceLogin = false
		c.AccountName = acct.Name
		c.AccountEmail = acct.Email
	}); err != nil {
		return a.GetState(), err
	}
	a.setClient(client)
	runtime.WindowShow(a.ctx)
	return a.GetState(), nil
}

// CancelConnect stops waiting for the browser sign-in.
func (a *App) CancelConnect() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancelConnect != nil {
		a.cancelConnect()
	}
}

// Disconnect signs out: the token is revoked at Dropbox and forgotten here, and
// the next sign-in asks for the Dropbox password again.
func (a *App) Disconnect() State {
	a.queue.Pause()
	if c := a.dropbox(); c != nil {
		ctx, cancel := context.WithTimeout(a.ctx, 4*time.Second)
		if err := c.RevokeToken(ctx); err != nil {
			log.Printf("revoke token: %v", err) // offline: the token is still forgotten below
		}
		cancel()
	}
	_ = a.cfg.Update(func(c *config.Config) {
		c.RefreshToken, c.AccountName, c.AccountEmail = "", "", ""
		c.ForceLogin = true
	})
	a.setClient(nil)
	return a.GetState()
}

// ---- Left panel: this computer ----

func (a *App) Places() []localfs.Place { return localfs.Places() }

func (a *App) ListLocal(dir string) (*localfs.Listing, error) {
	if dir == "" {
		dir = a.cfg.Get().LastLocal
	}
	if dir == "" {
		if places := localfs.Places(); len(places) > 0 {
			dir = places[0].Path
		}
	}
	l, err := localfs.List(dir)
	if err != nil {
		return nil, friendlyLocalError(err)
	}
	_ = a.cfg.Update(func(c *config.Config) { c.LastLocal = l.Path })
	return l, nil
}

func friendlyLocalError(err error) error {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return errors.New("err.folderGone")
	case errors.Is(err, os.ErrPermission):
		return errors.New("err.folderDenied")
	}
	return err
}

// ChooseFolder shows the Windows folder picker.
func (a *App) ChooseFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            i18n.T(a.lang(), "pick.folder"),
		DefaultDirectory: a.cfg.Get().LastLocal,
	})
}

// ChooseFiles shows the Windows file picker for photos and videos.
func (a *App) ChooseFiles() ([]string, error) {
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            i18n.T(a.lang(), "pick.files"),
		DefaultDirectory: a.cfg.Get().LastLocal,
		Filters: []runtime.FileFilter{
			{DisplayName: i18n.T(a.lang(), "filter.media"), Pattern: localfs.PickerPattern()},
			{DisplayName: i18n.T(a.lang(), "filter.all"), Pattern: "*.*"},
		},
	})
}

// ---- Right panel: Dropbox ----

type DropboxEntry struct {
	Name     string       `json:"name"`
	Path     string       `json:"path"`
	Kind     localfs.Kind `json:"kind"`
	Size     int64        `json:"size"`
	Modified time.Time    `json:"modified"`
	Thumb    bool         `json:"thumb"`
}

type DropboxListing struct {
	Path    string          `json:"path"`
	Parent  string          `json:"parent"`
	Crumbs  []localfs.Crumb `json:"crumbs"`
	Entries []DropboxEntry  `json:"entries"`
}

var dropboxThumbExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".tiff": true, ".tif": true, ".gif": true, ".webp": true, ".bmp": true, ".heic": true}

func (a *App) ListDropbox(folder string) (*DropboxListing, error) {
	c := a.dropbox()
	if c == nil {
		return nil, dbx.ErrNotLoggedIn
	}
	folder = strings.TrimRight(folder, "/")
	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Minute)
	defer cancel()
	entries, err := c.ListFolder(ctx, folder)
	if err != nil {
		var ae *dbx.APIError
		if folder != "" && errors.As(err, &ae) && strings.Contains(ae.Summary, "not_found") {
			return a.ListDropbox("") // the remembered folder was deleted
		}
		return nil, dropboxError(err)
	}
	l := &DropboxListing{Path: folder, Crumbs: []localfs.Crumb{{Name: "Dropbox", Path: ""}}}
	if folder != "" {
		l.Parent = path.Dir(folder)
		if l.Parent == "/" {
			l.Parent = ""
		}
		acc := ""
		for _, part := range strings.Split(strings.Trim(folder, "/"), "/") {
			acc += "/" + part
			l.Crumbs = append(l.Crumbs, localfs.Crumb{Name: part, Path: acc})
		}
	}
	for _, e := range entries {
		de := DropboxEntry{Name: e.Name, Path: e.PathDisplay, Size: e.Size, Modified: e.ServerModified}
		switch e.Tag {
		case "folder":
			de.Kind = localfs.Folder
		case "file":
			de.Kind = localfs.KindOf(e.Name)
			de.Thumb = dropboxThumbExt[strings.ToLower(path.Ext(e.Name))] && e.Size < 20<<20
		default:
			continue
		}
		l.Entries = append(l.Entries, de)
	}
	sort.SliceStable(l.Entries, func(i, j int) bool {
		x, y := l.Entries[i], l.Entries[j]
		if (x.Kind == localfs.Folder) != (y.Kind == localfs.Folder) {
			return x.Kind == localfs.Folder
		}
		return localfs.NaturalLess(strings.ToLower(x.Name), strings.ToLower(y.Name))
	})
	_ = a.cfg.Update(func(c *config.Config) { c.LastDropbox = folder })
	return l, nil
}

func (a *App) CreateDropboxFolder(parent, name string) (string, error) {
	c := a.dropbox()
	if c == nil {
		return "", dbx.ErrNotLoggedIn
	}
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsAny(name, `/\`) {
		return "", errors.New("err.folderName")
	}
	p := path.Join("/", parent, name)
	ctx, cancel := context.WithTimeout(a.ctx, time.Minute)
	defer cancel()
	if err := c.CreateFolder(ctx, p); err != nil {
		return "", dropboxError(err)
	}
	return p, nil
}

// ---- Organising Dropbox: move, copy, rename, share ----

// OpResult summarises a move or copy of several items.
type OpResult struct {
	Done       int    `json:"done"`
	Failed     int    `json:"failed"`
	FirstError string `json:"firstError,omitempty"`
}

// MoveDropbox moves files/folders into dest (cut & paste).
func (a *App) MoveDropbox(paths []string, dest string) (OpResult, error) {
	return a.relocate(paths, dest, true)
}

// CopyDropbox copies files/folders into dest (copy & paste).
func (a *App) CopyDropbox(paths []string, dest string) (OpResult, error) {
	return a.relocate(paths, dest, false)
}

func (a *App) relocate(paths []string, dest string, move bool) (OpResult, error) {
	var res OpResult
	c := a.dropbox()
	if c == nil {
		return res, dbx.ErrNotLoggedIn
	}
	dest = strings.TrimRight(dest, "/")
	var items []dbx.Relocation
	for _, p := range paths {
		src := strings.TrimRight(p, "/")
		parent := path.Dir(src)
		if parent == "/" {
			parent = ""
		}
		low, lowDest := strings.ToLower(src), strings.ToLower(dest)
		switch {
		case lowDest == low || strings.HasPrefix(lowDest+"/", low+"/"):
			// A folder can't go inside itself.
			res.Failed++
			if res.FirstError == "" {
				res.FirstError = "err.moveIntoItself"
			}
			continue
		case move && strings.EqualFold(parent, dest):
			res.Done++ // already there
			continue
		}
		items = append(items, dbx.Relocation{From: src, To: dest + "/" + path.Base(src)})
	}
	if len(items) == 0 {
		return res, nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, 15*time.Minute)
	defer cancel()
	results, err := c.Relocate(ctx, items, move)
	if err != nil {
		log.Printf("relocate (move=%v) to %q: %v", move, dest, err)
		return res, dropboxError(err)
	}
	for _, r := range results {
		if r.Err != nil {
			log.Printf("relocate item: %v", r.Err)
			res.Failed++
			if res.FirstError == "" {
				res.FirstError = dropboxError(r.Err).Error()
			}
			continue
		}
		res.Done++
	}
	return res, nil
}

// DeleteDropbox deletes files/folders from Dropbox (they go to the account's
// deleted-files area). The UI always asks for confirmation first.
func (a *App) DeleteDropbox(paths []string) (OpResult, error) {
	var res OpResult
	c := a.dropbox()
	if c == nil {
		return res, dbx.ErrNotLoggedIn
	}
	var clean []string
	for _, p := range paths {
		p = strings.TrimRight(p, "/")
		if p != "" { // never the Dropbox root
			clean = append(clean, p)
		}
	}
	if len(clean) == 0 {
		return res, nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, 15*time.Minute)
	defer cancel()
	results, err := c.DeleteBatch(ctx, clean)
	if err != nil {
		log.Printf("delete %d item(s): %v", len(clean), err)
		return res, dropboxError(err)
	}
	for _, r := range results {
		if r.Err != nil {
			log.Printf("delete item: %v", r.Err)
			res.Failed++
			if res.FirstError == "" {
				res.FirstError = dropboxError(r.Err).Error()
			}
			continue
		}
		res.Done++
	}
	return res, nil
}

// RenameDropbox renames a file or folder; it returns the new path.
func (a *App) RenameDropbox(p, name string) (string, error) {
	c := a.dropbox()
	if c == nil {
		return "", dbx.ErrNotLoggedIn
	}
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsAny(name, `/\`) {
		return "", errors.New("err.folderName")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Minute)
	defer cancel()
	e, err := c.Rename(ctx, p, name)
	if err != nil {
		return "", dropboxError(err)
	}
	return e.PathDisplay, nil
}

// ShareLink creates (or reuses) a Dropbox link to a file or folder and copies it to the clipboard.
func (a *App) ShareLink(p string) (string, error) {
	c := a.dropbox()
	if c == nil {
		return "", dbx.ErrNotLoggedIn
	}
	ctx, cancel := context.WithTimeout(a.ctx, time.Minute)
	defer cancel()
	url, err := c.SharedLink(ctx, p)
	if err != nil {
		log.Printf("shared link for %q: %v", p, err)
		return "", dropboxError(err)
	}
	runtime.ClipboardSetText(a.ctx, url)
	return url, nil
}

// dropboxError turns Dropbox API errors into "err.*" keys the UI translates.
func dropboxError(err error) error {
	if errors.Is(err, dbx.ErrNotLoggedIn) || errors.Is(err, dbx.ErrMissingScope) {
		return err
	}
	var ae *dbx.APIError
	if !errors.As(err, &ae) {
		if dbx.Retryable(err) {
			return errors.New("err.network")
		}
		return err
	}
	s := ae.Summary
	key := ""
	switch {
	case strings.Contains(s, "into_itself"):
		key = "err.moveIntoItself"
	case strings.Contains(s, "too_many_files"):
		key = "err.tooManyFiles"
	case strings.Contains(s, "conflict"):
		key = "err.conflict"
	case strings.Contains(s, "insufficient_space"), strings.Contains(s, "insufficient_quota"):
		key = "err.dropboxFull"
	case strings.Contains(s, "no_write_permission"), strings.Contains(s, "access_denied"):
		key = "err.noWritePermission"
	case strings.Contains(s, "disallowed_name"), strings.Contains(s, "malformed_path"):
		key = "err.badName"
	case strings.Contains(s, "not_found"):
		key = "err.notFound"
	case strings.Contains(s, "too_many_write_operations"), ae.Status == 429:
		key = "err.dropboxBusy"
	case ae.Status >= 500:
		key = "err.dropboxDown"
	default:
		return errors.New("err.dropbox|" + s)
	}
	return errors.New(key)
}

// OpenInDropbox shows a file or folder on dropbox.com in the browser.
func (a *App) OpenInDropbox(p string, isFolder bool) {
	u := "https://www.dropbox.com/home"
	if isFolder {
		u += escapePath(p)
	} else {
		u += escapePath(path.Dir(p)) + "?preview=" + url.QueryEscape(path.Base(p))
	}
	runtime.BrowserOpenURL(a.ctx, u)
}

func escapePath(p string) string {
	if p == "/" || p == "" {
		return ""
	}
	parts := strings.Split(strings.Trim(p, "/"), "/")
	for i, s := range parts {
		parts[i] = url.PathEscape(s)
	}
	return "/" + strings.Join(parts, "/")
}

// ---- Queue ----

// Conflict is a file about to be uploaded whose name is already taken in Dropbox
// by a file of a different size (so certainly different content).
type Conflict struct {
	Name         string    `json:"name"`
	Dest         string    `json:"dest"`
	Size         int64     `json:"size"`
	ExistingSize int64     `json:"existingSize"`
	Modified     time.Time `json:"modified"` // when the Dropbox copy was last changed
}

// FindConflicts lists the files in paths that would clash with a different file
// already in Dropbox, so the user can choose to replace, keep both or skip them.
// Same-size files are left to the upload itself, which compares content hashes and
// skips identical ones. Problems reading Dropbox are logged and ignored: the upload
// still handles name clashes safely (by keeping both).
func (a *App) FindConflicts(paths []string, dest string) ([]Conflict, error) {
	c := a.dropbox()
	if c == nil {
		return nil, dbx.ErrNotLoggedIn
	}
	targets, err := uploader.Targets(paths, dest)
	if err != nil {
		return nil, friendlyLocalError(err)
	}
	byFolder := map[string][]uploader.Target{}
	var folders []string
	for _, t := range targets {
		f := strings.ToLower(path.Dir(t.Dest))
		if _, ok := byFolder[f]; !ok {
			folders = append(folders, f)
		}
		byFolder[f] = append(byFolder[f], t)
	}
	// Parents first, so that folders inside a missing folder are not looked up.
	sort.Slice(folders, func(i, j int) bool { return strings.Count(folders[i], "/") < strings.Count(folders[j], "/") })
	ctx, cancel := context.WithTimeout(a.ctx, time.Minute)
	defer cancel()
	missing := map[string]bool{}
	var out []Conflict
	for _, f := range folders {
		if missing[path.Dir(f)] {
			missing[f] = true
			continue
		}
		entries, err := c.ListFolder(ctx, f)
		if err != nil {
			var ae *dbx.APIError
			if errors.As(err, &ae) && strings.Contains(ae.Summary, "not_found") {
				missing[f] = true
			} else {
				log.Printf("conflict check %s: %v", f, err)
			}
			continue
		}
		existing := map[string]dbx.Entry{}
		for _, e := range entries {
			if e.Tag == "file" {
				existing[strings.ToLower(e.Name)] = e
			}
		}
		for _, t := range byFolder[f] {
			if e, ok := existing[strings.ToLower(path.Base(t.Dest))]; ok && e.Size != t.Size {
				out = append(out, Conflict{Name: path.Base(t.Dest), Dest: t.Dest, Size: t.Size, ExistingSize: e.Size, Modified: e.ServerModified})
			}
		}
	}
	return out, nil
}

// Enqueue adds files and folders to the upload list. onConflict is "replace", "skip"
// or "" (keep both) for files whose name is taken in Dropbox by a different file.
func (a *App) Enqueue(paths []string, dest string, onConflict string) (int, error) {
	if a.dropbox() == nil {
		return 0, dbx.ErrNotLoggedIn
	}
	n, err := a.queue.Enqueue(paths, dest, onConflict)
	if err != nil {
		return n, friendlyLocalError(err)
	}
	a.queue.Resume()
	return n, nil
}

func (a *App) GetQueue() uploader.Update { return a.queue.Snapshot() }
func (a *App) Pause()                    { a.queue.Pause() }
func (a *App) Resume()                   { a.queue.Resume() }
func (a *App) CancelAll()                { a.queue.CancelAll() }
func (a *App) ClearFinished()            { a.queue.ClearFinished() }
func (a *App) RetryFailed()              { a.queue.Retry(nil) }
func (a *App) Retry(ids []int64)         { a.queue.Retry(ids) }
func (a *App) Remove(ids []int64)        { a.queue.Remove(ids) }
func (a *App) MoveToTop(ids []int64)     { a.queue.MoveToTop(ids) }
func (a *App) Move(id int64, delta int)  { a.queue.Move(id, delta) }
func (a *App) SetViewMode(mode string) {
	_ = a.cfg.Update(func(c *config.Config) { c.ViewMode = mode })
}

// SetDropboxViewMode remembers "grid" or "list" for the Dropbox panel.
func (a *App) SetDropboxViewMode(mode string) {
	_ = a.cfg.Update(func(c *config.Config) { c.DbxViewMode = mode })
}
func (a *App) SetWorkers(n int) {
	a.queue.SetWorkers(n)
	_ = a.cfg.Update(func(c *config.Config) { c.Workers = n })
}

// CheckForUpdate returns a newer published release, or nil when this is the latest
// one or GitHub cannot be reached.
func (a *App) CheckForUpdate() *update.Release {
	ctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
	defer cancel()
	r, err := update.Latest(ctx, version)
	if err != nil {
		log.Printf("update check: %v", err)
		return nil
	}
	if r != nil {
		log.Printf("update available: %s", r.Version)
	}
	return r
}

// OpenLogFolder opens the folder with the log and queue files (for troubleshooting).
func (a *App) OpenLogFolder() {
	dir := config.DataDir()
	switch goruntime.GOOS {
	case "windows":
		_ = exec.Command("explorer", dir).Start()
	case "darwin":
		_ = exec.Command("open", dir).Start()
	default:
		_ = exec.Command("xdg-open", dir).Start()
	}
}
