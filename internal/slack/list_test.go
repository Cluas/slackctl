package slack

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEmptyListsMarshalAsArrays(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"ok":true,"messages":[],"channels":[],"members":[{"id":"U1","is_bot":true}],"files":[]}`)
	}))
	defer srv.Close()
	c := NewClient(Auth{Type: AuthBrowser}, srv.URL)

	tests := []struct {
		name string
		list func() (any, error)
		want string
	}{
		{"message list", func() (any, error) { return c.FetchChannelHistory("C1", 20) }, "[]"},
		{"message list --thread-ts", func() (any, error) { return c.FetchThread("C1", "1.0", 20) }, "[]"},
		{"channel list", func() (any, error) { return c.ListConversations("public_channel", 20, true) }, "[]"},
		{"user list without bots", func() (any, error) { return c.ListUsers(20, false) }, "[]"},
		{"file list", func() (any, error) { return c.ListFiles("", "", "", 20) }, `{"files":[],"total":0}`},
		{"message saved", func() (any, error) { return c.FetchSavedItems("", 20) },
			`{"counts":{"total":0,"uncompleted":0,"completed":0,"archived":0},"items":[]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.list()
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
