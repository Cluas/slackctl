package slack

import (
	"fmt"
	"strconv"
)

// ThreadSubscription is one thread from the user's Threads view: a thread the
// user replied in, was mentioned in, or follows.
type ThreadSubscription struct {
	ChannelID   string           `json:"channel_id"`
	ChannelName string           `json:"channel_name,omitempty"`
	ThreadTS    string           `json:"thread_ts"` // ts of the thread's root message
	Latest      string           `json:"latest"`    // ts of the newest reply
	LastRead    string           `json:"last_read"`
	Unread      bool             `json:"unread"`
	Priority    bool             `json:"priority,omitempty"`
	Messages    []MessageSummary `json:"messages,omitzero"` // set by --fetch
	Error       string           `json:"error,omitempty"`   // set when --fetch failed for this thread
}

// FetchThreadSubscriptions lists the user's thread subscriptions, newest
// activity first, via subscriptions.thread.getTimestamps. That endpoint backs
// the Threads view in the Slack client; it is undocumented and requires
// browser auth. With unreadOnly, only threads with unread replies are listed.
func (c *Client) FetchThreadSubscriptions(limit int, unreadOnly bool) ([]ThreadSubscription, error) {
	if limit < 1 {
		return nil, fmt.Errorf("limit must be at least 1, got %d", limit)
	}
	mode := "all_subscriptions"
	if unreadOnly {
		mode = "unread_subscriptions"
	}
	params := map[string]string{
		"mode":                mode,
		"limit":               strconv.Itoa(min(limit, 50)),
		"priority_mode":       "all",
		"fetch_threads_state": "false",
	}

	threads := []ThreadSubscription{}
	for {
		resp, err := c.API("subscriptions.thread.getTimestamps", params)
		if err != nil {
			return nil, err
		}
		for _, s := range getArray(resp, "subscriptions") {
			threads = append(threads, parseThreadSubscription(toRecord(s)))
		}
		cursor := getString(resp, "response_metadata", "next_cursor")
		if cursor == "" || len(threads) >= limit {
			break
		}
		params["cursor"] = cursor
	}
	if len(threads) > limit {
		threads = threads[:limit]
	}
	return threads, nil
}

func parseThreadSubscription(rec map[string]any) ThreadSubscription {
	latest := stringVal(rec, "latest")
	lastRead := stringVal(rec, "last_read")
	priority, _ := rec["priority"].(bool)
	return ThreadSubscription{
		ChannelID: stringVal(rec, "channel_id"),
		ThreadTS:  stringVal(rec, "timestamp"),
		Latest:    latest,
		LastRead:  lastRead,
		// Slack ts values have a fixed-width fraction, so string order is time order.
		Unread:   latest > lastRead,
		Priority: priority,
	}
}

// FetchLatestReplies returns a thread's root message followed by its newest
// replies in time order, at most limit messages in total. With oldest set,
// only replies after that ts are included.
//
// conversations.replies pages from the oldest reply, so every page is read and
// only the tail is kept.
func (c *Client) FetchLatestReplies(channelID, threadTS, oldest string, limit int) ([]MessageSummary, error) {
	if limit < 1 {
		return nil, fmt.Errorf("limit must be at least 1, got %d", limit)
	}
	params := map[string]string{
		"channel": channelID,
		"ts":      threadTS,
		"limit":   "200",
	}
	if oldest != "" {
		params["oldest"] = oldest
	}
	var root, replies []MessageSummary
	for {
		resp, err := c.API("conversations.replies", params)
		if err != nil {
			return nil, err
		}
		for _, m := range getArray(resp, "messages") {
			msg := *parseMessage(toRecord(m), channelID)
			if msg.TS == threadTS {
				root = []MessageSummary{msg} // Slack may repeat the root on every page
				continue
			}
			replies = append(replies, msg)
		}
		cursor := getString(resp, "response_metadata", "next_cursor")
		if cursor == "" {
			break
		}
		params["cursor"] = cursor
	}
	if keep := limit - len(root); len(replies) > keep {
		replies = replies[len(replies)-keep:]
	}
	return append(root, replies...), nil
}
