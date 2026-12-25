package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// fakeUnreadSlack serves client.counts with the given channels marked unread.
// conversations.history returns one message for C_OK, nothing for C_EMPTY and
// not_in_channel for C_FAIL.
func fakeUnreadSlack(t *testing.T, unread ...string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ch := r.FormValue("channel")
		var resp map[string]any
		switch {
		case strings.HasSuffix(r.URL.Path, "/client.counts"):
			chans := []map[string]any{}
			for _, id := range unread {
				chans = append(chans, map[string]any{"id": id, "has_unreads": true})
			}
			resp = map[string]any{"ok": true, "channels": chans}
		case strings.HasSuffix(r.URL.Path, "/conversations.info"):
			resp = map[string]any{"ok": true, "channel": map[string]any{"id": ch, "name": ch, "last_read": "1.0"}}
		case strings.HasSuffix(r.URL.Path, "/conversations.history") && ch == "C_FAIL":
			resp = map[string]any{"ok": false, "error": "not_in_channel"}
		case strings.HasSuffix(r.URL.Path, "/conversations.history") && ch == "C_OK":
			resp = map[string]any{"ok": true, "messages": []map[string]any{{"ts": "2.0", "text": "hi"}}}
		default:
			resp = map[string]any{"ok": true, "messages": []any{}}
		}
		json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("SLACK_TOKEN", "xoxc-test")
	t.Setenv("SLACK_COOKIE_D", "xoxd-test")
	t.Setenv("SLACK_WORKSPACE_URL", srv.URL)
}

// runUnread runs `message unread` with args and returns what it printed.
func runUnread(t *testing.T, args ...string) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	cmd := newMessageUnreadCmd()
	cmd.SetArgs(args)
	runErr := cmd.Execute()
	os.Stdout = stdout
	w.Close()
	out, _ := io.ReadAll(r)
	if runErr != nil {
		t.Fatal(runErr)
	}
	return string(out)
}

func TestUnreadFetch_ReportsErrorsAndEmptyMessages(t *testing.T) {
	fakeUnreadSlack(t, "C_OK", "C_EMPTY", "C_FAIL")
	var got []map[string]any
	if err := json.Unmarshal([]byte(runUnread(t, "--fetch")), &got); err != nil {
		t.Fatal(err)
	}
	byID := map[string]map[string]any{}
	for _, ch := range got {
		byID[ch["channel_id"].(string)] = ch
	}

	if msgs, _ := byID["C_OK"]["messages"].([]any); len(msgs) != 1 {
		t.Errorf("C_OK: messages = %v, want 1 message", byID["C_OK"]["messages"])
	}
	if msgs, ok := byID["C_EMPTY"]["messages"].([]any); !ok || len(msgs) != 0 {
		t.Errorf("C_EMPTY: messages = %#v, want []", byID["C_EMPTY"]["messages"])
	}
	if e, _ := byID["C_FAIL"]["error"].(string); !strings.Contains(e, "not_in_channel") {
		t.Errorf("C_FAIL: error = %q, want not_in_channel", e)
	}
	if _, ok := byID["C_OK"]["error"]; ok {
		t.Errorf("C_OK: unexpected error field")
	}
}

func TestUnread_WithoutFetchOmitsMessages(t *testing.T) {
	fakeUnreadSlack(t, "C_OK")
	if out := runUnread(t); strings.Contains(out, `"messages"`) {
		t.Errorf("messages present without --fetch:\n%s", out)
	}
}

func TestUnread_NoneIsEmptyArray(t *testing.T) {
	fakeUnreadSlack(t)
	if out := strings.TrimSpace(runUnread(t)); out != "[]" {
		t.Errorf("got %q, want []", out)
	}
}
