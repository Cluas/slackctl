package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/cluas/slackctl/internal/auth"
	islack "github.com/cluas/slackctl/internal/slack"
)

func newMessageCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "message",
		Short: "Read/write Slack messages",
	}
	cmd.AddCommand(
		newMessageGetCmd(),
		newMessageListCmd(),
		newMessageUnreadCmd(),
		newMessageSavedCmd(),
		newMessageThreadsCmd(),
		newMessageSendCmd(),
		newMessageEditCmd(),
		newMessageDeleteCmd(),
		newMessageReactCmd(),
	)
	return cmd
}

func newMessageGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <url-or-channel> [timestamp]",
		Short: "Fetch a single message",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, channelID, ts, err := resolveMessageTarget(args)
			if err != nil {
				return err
			}
			msg, err := client.FetchMessage(channelID, ts)
			if err != nil {
				return err
			}
			return printJSON(msg)
		},
	}
}

func newMessageListCmd() *cobra.Command {
	var threadTS string
	var limit int
	cmd := &cobra.Command{
		Use:   "list <url-or-channel> [timestamp]",
		Short: "List channel history or thread replies",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, channelID, _, err := resolveMessageTarget(args)
			if err != nil {
				return err
			}
			if threadTS != "" {
				msgs, err := client.FetchThread(channelID, threadTS, limit)
				if err != nil {
					return err
				}
				return printJSON(msgs)
			}
			msgs, err := client.FetchChannelHistory(channelID, limit)
			if err != nil {
				return err
			}
			return printJSON(msgs)
		},
	}
	cmd.Flags().StringVar(&threadTS, "thread-ts", "", "Thread parent timestamp")
	cmd.Flags().IntVar(&limit, "limit", 20, "Max messages to return")
	return cmd
}

func newMessageSendCmd() *cobra.Command {
	var threadTS, blocks string
	cmd := &cobra.Command{
		Use:   "send <channel-or-url> <text>",
		Short: "Post a message to a channel or thread",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Validate --blocks first: a typo should not cost an API call or
			// open a DM.
			if blocks != "" {
				raw, err := readBlocks(blocks)
				if err != nil {
					return err
				}
				blocks = raw
			}
			client, channelID, err := resolveChannel(args[0])
			if err != nil {
				return err
			}
			text := strings.Join(args[1:], " ")
			resp, err := client.SendMessageBlocks(channelID, text, threadTS, blocks)
			if err != nil {
				return err
			}
			return printJSON(resp)
		},
	}
	cmd.Flags().StringVar(&threadTS, "thread-ts", "", "Reply in thread")
	cmd.Flags().StringVar(&blocks, "blocks", "", "Block Kit blocks as a JSON array (inline, @file, or - for stdin); <text> is still what notifications and message list show")
	return cmd
}

// readBlocks accepts a Block Kit JSON array inline, "@file", or "-" for stdin,
// and checks that it is a JSON array before sending.
func readBlocks(v string) (string, error) {
	var data []byte
	var err error
	switch {
	case v == "-":
		data, err = io.ReadAll(os.Stdin)
	case strings.HasPrefix(v, "@"):
		data, err = os.ReadFile(v[1:])
	default:
		data = []byte(v)
	}
	if err != nil {
		return "", fmt.Errorf("read blocks: %w", err)
	}
	var arr []any
	if err := json.Unmarshal(data, &arr); err != nil {
		return "", fmt.Errorf("--blocks must be a JSON array: %w", err)
	}
	if arr == nil { // JSON null unmarshals into a nil slice without error
		return "", fmt.Errorf("--blocks must be a JSON array, got null")
	}
	return string(data), nil
}

func newMessageEditCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "edit <url-or-channel> <timestamp> <text>",
		Short: "Edit a message",
		Args:  cobra.MinimumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, channelID, ts, err := resolveMessageTarget(args[:2])
			if err != nil {
				return err
			}
			text := strings.Join(args[2:], " ")
			resp, err := client.EditMessage(channelID, ts, text)
			if err != nil {
				return err
			}
			return printJSON(resp)
		},
	}
}

func newMessageDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <url-or-channel> [timestamp]",
		Short: "Delete a message",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, channelID, ts, err := resolveMessageTarget(args)
			if err != nil {
				return err
			}
			resp, err := client.DeleteMessage(channelID, ts)
			if err != nil {
				return err
			}
			return printJSON(resp)
		},
	}
}

func newMessageReactCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "react",
		Short: "Manage reactions",
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "add <url-or-channel> <timestamp> <emoji>",
			Short: "Add a reaction",
			Args:  cobra.ExactArgs(3),
			RunE: func(cmd *cobra.Command, args []string) error {
				client, channelID, ts, err := resolveMessageTarget(args[:2])
				if err != nil {
					return err
				}
				_, err = client.AddReaction(channelID, ts, normalizeEmoji(args[2]))
				if err != nil {
					return err
				}
				fmt.Println("Reaction added.")
				return nil
			},
		},
		&cobra.Command{
			Use:   "remove <url-or-channel> <timestamp> <emoji>",
			Short: "Remove a reaction",
			Args:  cobra.ExactArgs(3),
			RunE: func(cmd *cobra.Command, args []string) error {
				client, channelID, ts, err := resolveMessageTarget(args[:2])
				if err != nil {
					return err
				}
				_, err = client.RemoveReaction(channelID, ts, normalizeEmoji(args[2]))
				if err != nil {
					return err
				}
				fmt.Println("Reaction removed.")
				return nil
			},
		},
	)
	return cmd
}

// resolveMessageTarget parses args into client + channelID + ts.
// args[0] can be a Slack URL or channel name/ID; args[1] is optional ts.
func resolveMessageTarget(args []string) (*islack.Client, string, string, error) {
	// Try as Slack URL
	ref, err := islack.ParseMessageURL(args[0])
	if err == nil {
		client, _, err := auth.ResolveClient(ref.WorkspaceURL)
		if err != nil {
			return nil, "", "", err
		}
		ts := ref.Timestamp
		if len(args) > 1 {
			ts = args[1]
		}
		return client, ref.ChannelID, ts, nil
	}
	// Channel name/ID + ts
	client, channelID, err := resolveChannel(args[0])
	if err != nil {
		return nil, "", "", err
	}
	ts := ""
	if len(args) > 1 {
		ts = args[1]
	}
	return client, channelID, ts, nil
}

// resolveChannel resolves a channel input to client + channelID.
// Handles channel IDs, channel names, and user IDs (opens DM).
func resolveChannel(input string) (*islack.Client, string, error) {
	client, _, err := auth.ResolveClient(workspaceFlag)
	if err != nil {
		return nil, "", err
	}
	// User ID → open DM
	if islack.IsUserID(input) {
		dmID, err := client.OpenDMChannel(input)
		if err != nil {
			return nil, "", fmt.Errorf("failed to open DM with %s: %w", input, err)
		}
		return client, dmID, nil
	}
	channelID, err := client.ResolveChannelID(input)
	if err != nil {
		return nil, "", err
	}
	return client, channelID, nil
}

func newMessageUnreadCmd() *cobra.Command {
	var limit int
	var fetchMessages bool
	var maxPerChannel int
	cmd := &cobra.Command{
		Use:   "unread",
		Short: "List channels with unread messages",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, err := auth.ResolveClient(workspaceFlag)
			if err != nil {
				return err
			}
			unreads, err := client.FetchUnreadChannels(limit)
			if err != nil {
				// Enterprise Grid: client.counts only works on enterprise org URL.
				// Auto-retry with enterprise workspace if available.
				errMsg := err.Error()
				if strings.Contains(errMsg, "team_is_restricted") || strings.Contains(errMsg, "enterprise_is_restricted") {
					eClient, _, eErr := auth.ResolveEnterpriseClient()
					if eErr == nil && eClient != nil {
						unreads, err = eClient.FetchUnreadChannels(limit)
					}
				}
				if err != nil {
					return err
				}
			}
			if fetchMessages {
				for i := range unreads {
					msgs, err := client.FetchUnreadMessages(unreads[i].ChannelID, maxPerChannel)
					if err != nil {
						unreads[i].Error = err.Error()
						continue
					}
					unreads[i].Messages = msgs
				}
			}
			return printJSON(unreads)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 50, "Max channels to return")
	cmd.Flags().BoolVar(&fetchMessages, "fetch", false, "Also fetch unread message content")
	cmd.Flags().IntVar(&maxPerChannel, "max-per-channel", 10, "Max messages per channel (with --fetch)")
	return cmd
}

func newMessageSavedCmd() *cobra.Command {
	var limit int
	var filter string
	var fetchMessages bool
	cmd := &cobra.Command{
		Use:   "saved",
		Short: "List saved-for-later messages (Later)",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, err := auth.ResolveClient(workspaceFlag)
			if err != nil {
				return err
			}
			result, err := client.FetchSavedItems(filter, limit)
			if err != nil {
				// Enterprise Grid: saved.list only works on enterprise org URL.
				// Auto-retry with enterprise workspace if available.
				errMsg := err.Error()
				if strings.Contains(errMsg, "team_is_restricted") || strings.Contains(errMsg, "enterprise_is_restricted") {
					eClient, _, eErr := auth.ResolveEnterpriseClient()
					if eErr == nil && eClient != nil {
						result, err = eClient.FetchSavedItems(filter, limit)
					}
				}
				if err != nil {
					return err
				}
			}
			for i := range result.Items {
				if result.Items[i].ChannelID == "" {
					continue
				}
				name, _ := client.ResolveChannelName(result.Items[i].ChannelID)
				result.Items[i].ChannelName = name
				if fetchMessages {
					msg, err := client.FetchMessage(result.Items[i].ChannelID, result.Items[i].TS)
					if err != nil {
						continue
					}
					// Thread replies aren't in channel history; fetch via conversations.replies.
					if msg.TS != result.Items[i].TS {
						replies, err := client.FetchThread(result.Items[i].ChannelID, result.Items[i].TS, 1)
						if err != nil || len(replies) == 0 || replies[0].TS != result.Items[i].TS {
							continue
						}
						msg = &replies[0]
					}
					result.Items[i].Message = msg
				}
			}
			return printJSON(result)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 50, "Max items to return")
	cmd.Flags().StringVar(&filter, "filter", "", "Filter: saved (in progress), completed, or archived (default: all)")
	cmd.Flags().BoolVar(&fetchMessages, "fetch", false, "Also fetch saved message content")
	return cmd
}

func newMessageThreadsCmd() *cobra.Command {
	var limit int
	var unreadOnly bool
	var fetchMessages bool
	var maxPerThread int
	cmd := &cobra.Command{
		Use:   "threads",
		Short: "List threads you are subscribed to (Threads view)",
		Long: `List threads you replied in, were mentioned in, or follow, newest activity first.

Uses subscriptions.thread.getTimestamps, the undocumented endpoint behind the
Slack client's Threads view. Requires browser auth (xoxc/xoxd).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if fetchMessages && maxPerThread < 1 {
				return fmt.Errorf("--max-per-thread must be at least 1, got %d", maxPerThread)
			}
			client, _, err := auth.ResolveClient(workspaceFlag)
			if err != nil {
				return err
			}
			threads, err := client.FetchThreadSubscriptions(limit, unreadOnly)
			if err != nil {
				// Enterprise Grid: like client.counts, this only works on the enterprise org URL.
				errMsg := err.Error()
				if strings.Contains(errMsg, "team_is_restricted") || strings.Contains(errMsg, "enterprise_is_restricted") {
					eClient, _, eErr := auth.ResolveEnterpriseClient()
					if eErr == nil && eClient != nil {
						threads, err = eClient.FetchThreadSubscriptions(limit, unreadOnly)
					}
				}
				if err != nil {
					return err
				}
			}
			names := map[string]string{}
			for i := range threads {
				ch := threads[i].ChannelID
				if _, ok := names[ch]; !ok {
					names[ch], _ = client.ResolveChannelName(ch)
				}
				threads[i].ChannelName = names[ch]
				if fetchMessages {
					oldest := ""
					if threads[i].Unread {
						oldest = threads[i].LastRead
					}
					msgs, err := client.FetchLatestReplies(ch, threads[i].ThreadTS, oldest, maxPerThread)
					if err != nil {
						threads[i].Error = err.Error()
						continue
					}
					threads[i].Messages = msgs
				}
			}
			return printJSON(threads)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 50, "Max threads to return")
	cmd.Flags().BoolVar(&unreadOnly, "unread", false, "Only threads with unread replies")
	cmd.Flags().BoolVar(&fetchMessages, "fetch", false, "Also fetch each thread's root and newest replies (unread replies only, if it has any)")
	cmd.Flags().IntVar(&maxPerThread, "max-per-thread", 10, "Max messages per thread, including the root (with --fetch)")
	return cmd
}

func normalizeEmoji(s string) string {
	return strings.Trim(s, ":")
}

