package cli

import (
	"sort"

	"github.com/cluas/slackctl/internal/auth"
	"github.com/spf13/cobra"
)

func newEmojiCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "emoji",
		Short: "Workspace custom emoji",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List workspace custom emoji (name, image URL, alias target)",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, err := auth.ResolveClient(workspaceFlag)
			if err != nil {
				return err
			}
			list, err := client.ListEmoji()
			if err != nil {
				return err
			}
			sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
			return printJSON(list)
		},
	})
	return cmd
}
