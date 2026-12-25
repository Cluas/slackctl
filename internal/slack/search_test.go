package slack

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

// fakeSearch serves search.messages like Slack does: count above 100 falls
// back to 20 per page. It records the count and page of every request.
func fakeSearch(t *testing.T, total int) (*Client, *[][2]int) {
	t.Helper()
	var calls [][2]int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count, _ := strconv.Atoi(r.FormValue("count"))
		page, _ := strconv.Atoi(r.FormValue("page"))
		calls = append(calls, [2]int{count, page})
		if count > 100 {
			count = 20
		}
		matches := []map[string]any{}
		for i := (page - 1) * count; i < min(page*count, total); i++ {
			matches = append(matches, map[string]any{
				"ts":      strconv.Itoa(i),
				"channel": map[string]any{"id": "C1", "name": "general"},
			})
		}
		pages := (total + count - 1) / count
		json.NewEncoder(w).Encode(map[string]any{
			"ok": true,
			"messages": map[string]any{
				"matches": matches,
				"total":   total,
				"paging":  map[string]any{"count": count, "total": total, "page": page, "pages": pages},
			},
		})
	}))
	t.Cleanup(srv.Close)
	c := NewClient(Auth{Type: AuthBrowser, XoxcToken: "xoxc-test", XoxdCookie: "xoxd-test"}, srv.URL)
	return c, &calls
}

func TestSearchMessages_LimitAbove100Paginates(t *testing.T) {
	c, calls := fakeSearch(t, 250)
	res, err := c.SearchMessages("deploy", 150)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Messages) != 150 {
		t.Fatalf("got %d messages, want 150", len(res.Messages))
	}
	if res.Messages[149].TS != "149" {
		t.Errorf("last message ts = %s, want 149 (pages out of order?)", res.Messages[149].TS)
	}
	want := [][2]int{{100, 1}, {100, 2}}
	if len(*calls) != len(want) || (*calls)[0] != want[0] || (*calls)[1] != want[1] {
		t.Errorf("requests (count, page) = %v, want %v", *calls, want)
	}
}

func TestSearchMessages_StopsWhenResultsRunOut(t *testing.T) {
	c, calls := fakeSearch(t, 130)
	res, err := c.SearchMessages("deploy", 500)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Messages) != 130 || res.Total != 130 {
		t.Fatalf("got %d messages (total %d), want 130", len(res.Messages), res.Total)
	}
	if len(*calls) != 2 {
		t.Errorf("made %d requests, want 2", len(*calls))
	}
}

func TestSearchMessages_SmallLimitIsOneRequest(t *testing.T) {
	c, calls := fakeSearch(t, 250)
	res, err := c.SearchMessages("deploy", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Messages) != 20 || len(*calls) != 1 || (*calls)[0] != [2]int{20, 1} {
		t.Errorf("got %d messages from requests %v, want 20 from [[20 1]]", len(res.Messages), *calls)
	}
}

func TestSearchMessages_NoMatchesEmitsEmptyArray(t *testing.T) {
	c, _ := fakeSearch(t, 0)
	res, err := c.SearchMessages("nothing", 20)
	if err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(res)
	if string(out) != `{"messages":[],"total":0}` {
		t.Errorf("got %s, want messages as []", out)
	}
}

func TestSearchMessages_RejectsNonPositiveLimit(t *testing.T) {
	c, calls := fakeSearch(t, 250)
	for _, limit := range []int{0, -1} {
		if _, err := c.SearchMessages("deploy", limit); err == nil {
			t.Errorf("limit %d: want an error", limit)
		}
	}
	if len(*calls) != 0 {
		t.Errorf("made %d requests, want 0", len(*calls))
	}
}
