package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

func newHarborCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "harbor",
		Short: "Simulate Harbor admin-style commands",
	}
	cmd.AddCommand(newHarborProjectsCmd())
	return cmd
}

func newHarborProjectsCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "projects",
		Short: "Project operations",
	}
	list := &cobra.Command{
		Use:   "list",
		Short: "List projects (simulated)",
		RunE: func(cmd *cobra.Command, args []string) error {
			items := []map[string]any{
				{"name":"team-a","public":false,"quota":"50Gi","id":101},
				{"name":"team-b","public":true,"quota":"0 (unlimited)","id":102},
			}
			meta := map[string]any{"count": len(items), "generated_at": time.Now().Format(time.RFC3339)}
			if wantJSON() || asJSON {
				return printJSON(map[string]any{"items": items, "meta": meta})
			}
			t := newTable("NAME","PUBLIC","QUOTA","ID")
			for _, it := range items {
				t.AddRow(fmt.Sprintf("%v", it["name"]), fmt.Sprintf("%v", it["public"]), fmt.Sprintf("%v", it["quota"]), fmt.Sprintf("%v", it["id"]))
			}
			t.Render()
			return nil
		},
	}
	list.Flags().BoolVar(&asJSON, "json", FalseDefault(), "Force JSON output (demo helper)")
	cmd.AddCommand(list)
	return cmd
}
