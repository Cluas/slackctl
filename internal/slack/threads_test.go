package slack

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

// fakeThreads serves subscriptions.thread.getTimestamps with n subscriptions,
// paged by cursor (the cursor is the next offset). Every third thread is unread.
// It records the form of every request.
func fakeThreads(t *testing.T, n int) (*Client, *[]map[string]string) {
	t.Helper()
	var calls []map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		calls = append(calls, map[string]string{
			"mode": r.FormValue("mode"), "limit": r.FormValue("limit"), "cursor": r.FormValue("cursor"),
		})
		limit, _ := strconv.Atoi(r.FormValue("limit"))
		start, _ := strconv.Atoi(r.FormValue("cursor"))
		subs := []map[string]any{}
		for i := start; i < min(start+limit, n); i++ {
			lastRead := "1700000100.000000"
			if i%3 == 0 {
				lastRead = "1700000050.000000"
			}
			subs = append(subs, map[string]any{
				"channel_id": "C1", "timestamp": "1700000000." + strconv.Itoa(100000+i),
				"latest": "1700000100.000000", "last_read": lastRead, "priority": i == 0,
			})
		}
		next := ""
		if start+limit < n {
			next = strconv.Itoa(start + limit)
		}
		json.NewEncoder(w).Encode(map[string]any{
			"ok": true, "subscriptions": subs,
			"response_metadata": map[string]any{"next_cursor": next},
		})
	}))
	t.Cleanup(srv.Close)
	c := NewClient(Auth{Type: AuthBrowser, XoxcToken: "xoxc-test", XoxdCookie: "xoxd-test"}, srv.URL)
	return c, &calls
}

func TestFetchThreadSubscriptions_PagesUntilLimit(t *testing.T) {
	c, calls := fakeThreads(t, 200)
	threads, err := c.FetchThreadSubscriptions(120, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(threads) != 120 {
		t.Fatalf("got %d threads, want 120", len(threads))
	}
	if len(*calls) != 3 || (*calls)[0]["limit"] != "50" || (*calls)[2]["cursor"] != "100" {
		t.Errorf("requests = %v, want 3 pages of 50", *calls)
	}
	if (*calls)[0]["mode"] != "all_subscriptions" {
		t.Errorf("mode = %q, want all_subscriptions", (*calls)[0]["mode"])
	}
}

func TestFetchThreadSubscriptions_StopsAtLastPage(t *testing.T) {
	c, calls := fakeThreads(t, 30)
	threads, err := c.FetchThreadSubscriptions(50, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(threads) != 30 || len(*calls) != 1 {
		t.Errorf("got %d threads in %d requests, want 30 in 1", len(threads), len(*calls))
	}
}

func TestFetchThreadSubscriptions_UnreadOnlyMode(t *testing.T) {
	c, calls := fakeThreads(t, 5)
	if _, err := c.FetchThreadSubscriptions(10, true); err != nil {
		t.Fatal(err)
	}
	if (*calls)[0]["mode"] != "unread_subscriptions" {
		t.Errorf("mode = %q, want unread_subscriptions", (*calls)[0]["mode"])
	}
}

func TestFetchThreadSubscriptions_Fields(t *testing.T) {
	c, _ := fakeThreads(t, 2)
	threads, err := c.FetchThreadSubscriptions(10, false)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(threads)
	want := `[{"channel_id":"C1","thread_ts":"1700000000.100000","latest":"1700000100.000000","last_read":"1700000050.000000","unread":true,"priority":true},` +
		`{"channel_id":"C1","thread_ts":"1700000000.100001","latest":"1700000100.000000","last_read":"1700000100.000000","unread":false}]`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
