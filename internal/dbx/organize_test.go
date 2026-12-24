package dbx

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeAPI starts a server answering Dropbox RPC endpoints with handler and
// returns a client pointed at it.
func fakeAPI(t *testing.T, handler func(endpoint string, body map[string]any) (int, string)) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(b, &body)
		status, resp := handler(strings.TrimPrefix(r.URL.Path, "/2/"), body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, resp)
	}))
	t.Cleanup(srv.Close)
	old := apiHost
	apiHost = srv.URL + "/2/"
	t.Cleanup(func() { apiHost = old })
	oldPoll := pollInterval
	pollInterval = 5 * time.Millisecond
	t.Cleanup(func() { pollInterval = oldPoll })

	tok := NewTokens("key", "refresh")
	tok.access, tok.expires = "token", time.Now().Add(time.Hour)
	return New(tok)
}

func TestRelocateWaitsForAsyncJob(t *testing.T) {
	checks := 0
	c := fakeAPI(t, func(ep string, body map[string]any) (int, string) {
		switch ep {
		case "files/move_batch_v2":
			if body["autorename"] != true {
				t.Errorf("autorename not set: %v", body)
			}
			return 200, `{".tag":"async_job_id","async_job_id":"job1"}`
		case "files/move_batch/check_v2":
			if body["async_job_id"] != "job1" {
				t.Errorf("job id %v", body["async_job_id"])
			}
			checks++
			if checks < 3 {
				return 200, `{".tag":"in_progress"}`
			}
			return 200, `{".tag":"complete","entries":[
				{".tag":"success","success":{".tag":"folder","name":"IMAGO Figueres","path_display":"/sol·licituds/IMAGO Figueres"}},
				{".tag":"failure","failure":{".tag":"relocation_error","relocation_error":{".tag":"cant_move_folder_into_itself"}}}]}`
		}
		return 404, `{"error_summary":"not_found/"}`
	})
	res, err := c.Relocate(context.Background(), []Relocation{
		{From: "/AAFCB/IMAGO Figueres", To: "/sol·licituds/IMAGO Figueres"},
		{From: "/a", To: "/a/b"},
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if checks != 3 {
		t.Fatalf("polled %d times", checks)
	}
	if res[0].Err != nil || res[0].Entry.PathDisplay != "/sol·licituds/IMAGO Figueres" {
		t.Fatalf("first result %+v", res[0])
	}
	if res[1].Err == nil || !strings.Contains(res[1].Err.Error(), "cant_move_folder_into_itself") {
		t.Fatalf("second result %+v", res[1])
	}
}

func TestSharedLinkReusesExisting(t *testing.T) {
	c := fakeAPI(t, func(ep string, body map[string]any) (int, string) {
		if ep == "sharing/create_shared_link_with_settings" {
			return 409, `{"error_summary":"shared_link_already_exists/metadata/","error":{".tag":"shared_link_already_exists",
				"shared_link_already_exists":{".tag":"metadata","metadata":{"url":"https://www.dropbox.com/scl/fo/abc"}}}}`
		}
		return 404, `{}`
	})
	url, err := c.SharedLink(context.Background(), "/Fotos")
	if err != nil || url != "https://www.dropbox.com/scl/fo/abc" {
		t.Fatalf("url %q err %v", url, err)
	}
}

func TestSharedLinkFallsBackToList(t *testing.T) {
	c := fakeAPI(t, func(ep string, body map[string]any) (int, string) {
		switch ep {
		case "sharing/create_shared_link_with_settings":
			return 409, `{"error_summary":"shared_link_already_exists/..","error":{".tag":"shared_link_already_exists"}}`
		case "sharing/list_shared_links":
			return 200, `{"links":[{"url":"https://www.dropbox.com/scl/fi/xyz"}]}`
		}
		return 404, `{}`
	})
	url, err := c.SharedLink(context.Background(), "/Fotos/a.jpg")
	if err != nil || url != "https://www.dropbox.com/scl/fi/xyz" {
		t.Fatalf("url %q err %v", url, err)
	}
}

func TestMissingScopeIsNotLogout(t *testing.T) {
	c := fakeAPI(t, func(ep string, body map[string]any) (int, string) {
		return 401, `{"error_summary":"missing_scope/..","error":{".tag":"missing_scope","required_scope":"sharing.write"}}`
	})
	_, err := c.SharedLink(context.Background(), "/x")
	if !errors.Is(err, ErrMissingScope) {
		t.Fatalf("err = %v", err)
	}
}

func TestDeleteBatchSyncAndAsync(t *testing.T) {
	for _, async := range []bool{false, true} {
		c := fakeAPI(t, func(ep string, body map[string]any) (int, string) {
			done := `{".tag":"complete","entries":[
				{".tag":"success","metadata":{".tag":"file","name":"a.jpg","path_display":"/Fotos/a.jpg"}},
				{".tag":"failure","failure":{".tag":"path_lookup","path_lookup":{".tag":"not_found"}}}]}`
			switch ep {
			case "files/delete_batch":
				entries, _ := body["entries"].([]any)
				if len(entries) != 2 || entries[0].(map[string]any)["path"] != "/Fotos/a.jpg" {
					t.Errorf("entries %v", body["entries"])
				}
				if async {
					return 200, `{".tag":"async_job_id","async_job_id":"j"}`
				}
				return 200, done
			case "files/delete_batch/check":
				return 200, done
			}
			return 404, `{}`
		})
		res, err := c.DeleteBatch(context.Background(), []string{"/Fotos/a.jpg", "/Fotos/gone.jpg"})
		if err != nil {
			t.Fatal(err)
		}
		if res[0].Err != nil || res[0].Entry.PathDisplay != "/Fotos/a.jpg" {
			t.Fatalf("async=%v first %+v", async, res[0])
		}
		if res[1].Err == nil || !strings.Contains(res[1].Err.Error(), "not_found") {
			t.Fatalf("async=%v second %+v", async, res[1])
		}
	}
}
