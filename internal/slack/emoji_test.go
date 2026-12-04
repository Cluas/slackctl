package slack

import "testing"

func TestResolveEmoji(t *testing.T) {
	got := map[string]Emoji{}
	for _, e := range resolveEmoji(map[string]any{
		"party":   "https://emoji.example/party.png",
		"yay":     "alias:party",
		"yay2":    "alias:yay",
		"thumbs":  "alias:+1",
		"badtype": 42,
	}) {
		got[e.Name] = e
	}
	if len(got) != 4 {
		t.Fatalf("want 4 emoji, got %d: %v", len(got), got)
	}
	if got["party"].URL != "https://emoji.example/party.png" || got["party"].AliasOf != "" {
		t.Errorf("party: %+v", got["party"])
	}
	if got["yay"].URL != "https://emoji.example/party.png" || got["yay"].AliasOf != "party" {
		t.Errorf("yay: %+v", got["yay"])
	}
	if got["yay2"].URL != "https://emoji.example/party.png" || got["yay2"].AliasOf != "party" {
		t.Errorf("yay2 (alias of alias): %+v", got["yay2"])
	}
	if got["thumbs"].URL != "" || got["thumbs"].AliasOf != "+1" {
		t.Errorf("thumbs (alias of standard emoji): %+v", got["thumbs"])
	}
}
