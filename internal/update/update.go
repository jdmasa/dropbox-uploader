// Package update asks GitHub whether a newer release of the app has been published.
package update

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const latestURL = "https://api.github.com/repos/jdmasa/dropbox-uploader/releases/latest"

// Release is a published version newer than the running one.
type Release struct {
	Version string `json:"version"`
	URL     string `json:"url"` // release page with the installer and the notes
}

// Latest returns the newest release when it is newer than current, or nil.
// Builds without a real version ("dev", "0.0.0") never report updates.
func Latest(ctx context.Context, current string) (*Release, error) {
	if _, ok := parse(current); !ok {
		return nil, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "DropboxUploader/"+current)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github: %s", resp.Status)
	}
	var r struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	if !Newer(r.TagName, current) {
		return nil, nil
	}
	return &Release{Version: strings.TrimPrefix(r.TagName, "v"), URL: r.HTMLURL}, nil
}

// Newer reports whether version a ("v1.2.3" or "1.2.3") is newer than b.
// Anything that is not a plain x.y.z version is never newer.
func Newer(a, b string) bool {
	va, ok := parse(a)
	if !ok {
		return false
	}
	vb, ok := parse(b)
	if !ok {
		return false
	}
	for i := range va {
		if va[i] != vb[i] {
			return va[i] > vb[i]
		}
	}
	return false
}

func parse(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, out != [3]int{}
}
