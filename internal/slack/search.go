package slack

import (
	"fmt"
	"strconv"
)

// searchPageMax is the largest page size search.messages / search.files accept.
// Larger counts are not rejected: Slack answers with a max_count_limit warning
// and silently falls back to 20 results per page.
const searchPageMax = 100

// SearchResult holds search results.
type SearchResult struct {
	Messages []MessageSummary `json:"messages,omitzero"`
	Files    []FileSummary    `json:"files,omitzero"`
	Total    int              `json:"total"`
}

// SearchMessages searches messages via search.messages API.
func (c *Client) SearchMessages(query string, count int) (*SearchResult, error) {
	matches, total, err := c.searchPages("search.messages", "messages", map[string]string{
		"query": query,
		"sort":  "timestamp",
	}, count)
	if err != nil {
		return nil, err
	}

	result := &SearchResult{Messages: []MessageSummary{}, Total: total}
	for _, m := range matches {
		rec := toRecord(m)
		channelRec := toRecord(rec["channel"])
		channelID := stringVal(channelRec, "id")
		msg := parseMessage(rec, channelID)
		msg.ChannelName = stringVal(channelRec, "name")
		result.Messages = append(result.Messages, *msg)
	}
	return result, nil
}

// SearchFiles searches files via search.files API.
func (c *Client) SearchFiles(query string, count int) (*SearchResult, error) {
	matches, total, err := c.searchPages("search.files", "files", map[string]string{
		"query": query,
	}, count)
	if err != nil {
		return nil, err
	}

	result := &SearchResult{Files: []FileSummary{}, Total: total}
	for _, f := range matches {
		fm := toRecord(f)
		result.Files = append(result.Files, FileSummary{
			ID:       stringVal(fm, "id"),
			Name:     stringVal(fm, "name"),
			Filetype: stringVal(fm, "filetype"),
			Mimetype: stringVal(fm, "mimetype"),
			Size:     intVal(fm, "size"),
			URL:      stringVal(fm, "url_private"),
		})
	}
	return result, nil
}

// searchPages requests pages of at most searchPageMax results until count
// matches are collected or the results run out. key is the response field
// holding matches and paging ("messages" or "files").
func (c *Client) searchPages(method, key string, params map[string]string, count int) ([]any, int, error) {
	if count < 1 {
		return nil, 0, fmt.Errorf("limit must be at least 1, got %d", count)
	}
	params["count"] = strconv.Itoa(min(count, searchPageMax))
	var matches []any
	total := 0
	for page := 1; ; page++ {
		params["page"] = strconv.Itoa(page)
		resp, err := c.API(method, params)
		if err != nil {
			return nil, 0, err
		}
		rec := toRecord(resp[key])
		got := getArray(rec, "matches")
		matches = append(matches, got...)
		total = intVal(rec, "total")
		pages := intVal(toRecord(rec["paging"]), "pages")
		if len(got) == 0 || len(matches) >= count || page >= pages {
			break
		}
	}
	if len(matches) > count {
		matches = matches[:count]
	}
	return matches, total, nil
}
