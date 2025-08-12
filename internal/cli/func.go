package cli

import (
	"time"

	"github.com/spf13/cobra"
)

func newFuncCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "func",
		Short: "Simulate Knative 'func' style commands",
	}
	cmd.AddCommand(newFuncStatusCmd())
	return cmd
}

func newFuncStatusCmd() *cobra.Command {
	var since string
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show simulated function status",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Simulate a status result
			status := map[string]any{
				"items": []map[string]any{
					{
						"name": "demo",
						"namespace": "default",
						"ready": true,
						"url": "https://demo.example.func",
						"revision": "r-0001",
						"age": "12m",
					},
				},
				"meta": map[string]any{
					"count": 1,
					"generated_at": time.Now().Format(time.RFC3339),
					"cli": "clixray-demo",
				},
			}
			if wantJSON() {
				return printJSON(status)
			}
			t := newTable("NAME", "NAMESPACE", "READY", "URL", "REVISION", "AGE")
			t.AddRow("demo", "default", "true", "https://demo.example.func", "r-0001", "12m")
			t.Render()
			_ = since // unused in demo
			return nil
		},
	}
	cmd.Flags().StringVar(&since, "since", "10m", "Show recent status since duration (demo only)")
	return cmd
}
