package dbx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Relocation is one item to move or copy.
type Relocation struct {
	From string `json:"from_path"`
	To   string `json:"to_path"`
}

// RelocationResult is the outcome for one item of a batch move/copy.
type RelocationResult struct {
	Entry *Entry
	Err   error
}

// pollInterval is how often a running batch job is checked (variable for tests).
var pollInterval = time.Second

// Relocate moves (move=true) or copies items in one batch. Name clashes in the
// destination are auto-renamed ("Photos (1)"). Large folders are processed by
// Dropbox in the background; this waits until the job finishes.
func (c *Client) Relocate(ctx context.Context, items []Relocation, move bool) ([]RelocationResult, error) {
	op := "copy"
	if move {
		op = "move"
	}
	arg := map[string]any{"entries": items, "autorename": true}
	entries, err := c.runBatch(ctx, "files/"+op+"_batch_v2", "files/"+op+"_batch/check_v2", arg)
	if err != nil {
		return nil, err
	}
	return parseRelocationEntries(entries, len(items), "success")
}

// DeleteBatch deletes files and folders (a folder takes its contents with it).
// Dropbox keeps them in the account's deleted-files area, so this is
// recoverable from the website for a while. One result per path.
func (c *Client) DeleteBatch(ctx context.Context, paths []string) ([]RelocationResult, error) {
	type entry struct {
		Path string `json:"path"`
	}
	list := make([]entry, len(paths))
	for i, p := range paths {
		list[i] = entry{p}
	}
	entries, err := c.runBatch(ctx, "files/delete_batch", "files/delete_batch/check", map[string]any{"entries": list})
	if err != nil {
		return nil, err
	}
	return parseRelocationEntries(entries, len(paths), "metadata")
}

// runBatch starts a Dropbox batch call and, if Dropbox answers with a
// background job, polls it until done. It returns the per-item entries.
func (c *Client) runBatch(ctx context.Context, start, check string, arg any) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := Retry(ctx, 4, func() error {
		return c.rpc(ctx, start, arg, &raw)
	}); err != nil {
		return nil, err
	}
	jobID := ""
	for {
		var head struct {
			Tag        string          `json:".tag"`
			AsyncJobID string          `json:"async_job_id"`
			Entries    json.RawMessage `json:"entries"`
		}
		if err := json.Unmarshal(raw, &head); err != nil {
			return nil, err
		}
		switch head.Tag {
		case "complete":
			return head.Entries, nil
		case "failed":
			return nil, &APIError{Status: 409, Summary: failureSummary(raw), Raw: raw}
		case "async_job_id":
			jobID = head.AsyncJobID
		case "in_progress":
		default:
			return nil, fmt.Errorf("unexpected batch status %q", head.Tag)
		}
		if jobID == "" {
			return nil, errors.New("missing async job id")
		}
		select {
		case <-time.After(pollInterval):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		raw = nil
		if err := Retry(ctx, 4, func() error {
			return c.rpc(ctx, check, map[string]any{"async_job_id": jobID}, &raw)
		}); err != nil {
			return nil, err
		}
	}
}

// successKey is the field holding the entry on success ("success" for
// move/copy, "metadata" for delete).
func parseRelocationEntries(raw json.RawMessage, n int, successKey string) ([]RelocationResult, error) {
	var entries []json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, err
	}
	res := make([]RelocationResult, n)
	for i := range res {
		if i >= len(entries) {
			res[i].Err = errors.New("missing result from Dropbox")
			continue
		}
		var e struct {
			Tag     string          `json:".tag"`
			Failure json.RawMessage `json:"failure"`
		}
		if err := json.Unmarshal(entries[i], &e); err != nil {
			res[i].Err = err
			continue
		}
		if e.Tag == "success" {
			var m map[string]json.RawMessage
			_ = json.Unmarshal(entries[i], &m)
			var en Entry
			if json.Unmarshal(m[successKey], &en) == nil {
				res[i].Entry = &en
				continue
			}
		}
		res[i].Err = &APIError{Status: 409, Summary: failureSummary(e.Failure), Raw: e.Failure}
	}
	return res, nil
}

// Rename gives a file or folder a new name in the same folder.
func (c *Client) Rename(ctx context.Context, path, newName string) (*Entry, error) {
	parent := path[:strings.LastIndex(path, "/")]
	var out struct {
		Metadata Entry `json:"metadata"`
	}
	err := Retry(ctx, 4, func() error {
		return c.rpc(ctx, "files/move_v2", map[string]any{
			"from_path":  path,
			"to_path":    parent + "/" + newName,
			"autorename": false,
		}, &out)
	})
	if err != nil {
		return nil, err
	}
	return &out.Metadata, nil
}

// SharedLink returns a "view" link to a file or folder, creating it if needed.
func (c *Client) SharedLink(ctx context.Context, path string) (string, error) {
	var created struct {
		URL string `json:"url"`
	}
	err := Retry(ctx, 4, func() error {
		return c.rpc(ctx, "sharing/create_shared_link_with_settings", map[string]any{"path": path}, &created)
	})
	if err == nil {
		return created.URL, nil
	}
	var ae *APIError
	if !errors.As(err, &ae) || !strings.Contains(ae.Summary, "shared_link_already_exists") {
		return "", err
	}
	// The link exists already: Dropbox usually includes it in the error...
	var exists struct {
		SharedLinkAlreadyExists struct {
			Metadata struct {
				URL string `json:"url"`
			} `json:"metadata"`
		} `json:"shared_link_already_exists"`
	}
	if json.Unmarshal(ae.Raw, &exists) == nil && exists.SharedLinkAlreadyExists.Metadata.URL != "" {
		return exists.SharedLinkAlreadyExists.Metadata.URL, nil
	}
	// ...otherwise look it up.
	var list struct {
		Links []struct {
			URL string `json:"url"`
		} `json:"links"`
	}
	if err := Retry(ctx, 4, func() error {
		return c.rpc(ctx, "sharing/list_shared_links", map[string]any{"path": path, "direct_only": true}, &list)
	}); err != nil {
		return "", err
	}
	if len(list.Links) == 0 {
		return "", errors.New("Dropbox did not return a link")
	}
	return list.Links[0].URL, nil
}
