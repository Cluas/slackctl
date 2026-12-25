package slack

import "strings"

// Emoji is a workspace custom emoji. Aliases are resolved to the target's URL.
type Emoji struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	AliasOf string `json:"alias_of,omitempty"`
}

// ListEmoji returns the workspace's custom emoji (emoji.list), with aliases resolved.
// Aliases of standard (Unicode) emoji have an empty URL and AliasOf set.
func (c *Client) ListEmoji() ([]Emoji, error) {
	resp, err := c.API("emoji.list", map[string]string{})
	if err != nil {
		return nil, err
	}
	return resolveEmoji(toRecord(resp["emoji"])), nil
}

// resolveEmoji turns emoji.list's {name: url-or-"alias:target"} map into a list with aliases resolved.
func resolveEmoji(raw map[string]any) []Emoji {
	urls := map[string]string{}
	for name, v := range raw {
		if s, ok := v.(string); ok {
			urls[name] = s
		}
	}
	out := make([]Emoji, 0, len(urls))
	for name, v := range urls {
		e := Emoji{Name: name, URL: v}
		for i := 0; i < 5 && strings.HasPrefix(e.URL, "alias:"); i++ {
			target := strings.TrimPrefix(e.URL, "alias:")
			e.AliasOf = target
			e.URL = urls[target] // empty when the alias points at a standard emoji
		}
		if strings.HasPrefix(e.URL, "alias:") {
			e.URL = ""
		}
		out = append(out, e)
	}
	return out
}
