package cli

import (
	"fmt"
	"sort"

	"clixray-demo/internal/exitcodes"
	"clixray-demo/internal/store"
	"github.com/spf13/cobra"
)

func newContextCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "context",
		Short: "Manage named contexts (endpoints/profiles)",
	}
	cmd.AddCommand(newContextListCmd(), newContextCreateCmd(), newContextUseCmd())
	return cmd
}

func newContextListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List saved contexts",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := store.Load()
			if err != nil {
				return die(exitcodes.Unknown, "failed to read config")
			}
			type row struct {
				Name string `json:"name"`
				Endpoint string `json:"endpoint"`
				Current bool `json:"current"`
			}
			var rows []row
			for name, ctx := range cfg.Contexts {
				rows = append(rows, row{Name: name, Endpoint: ctx.Endpoint, Current: name == cfg.Current})
			}
			sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
			if wantJSON() {
				return printJSON(map[string]any{"items": rows, "meta": map[string]any{"count": len(rows)}})
			}
			if len(rows) == 0 {
				fmt.Println("No contexts configured.")
				return nil
			}
			t := newTable("NAME", "ENDPOINT", "CURRENT")
			for _, r := range rows {
				t.AddRow(r.Name, r.Endpoint, fmt.Sprintf("%v", r.Current))
			}
			t.Render()
			return nil
		},
	}
}

func newContextCreateCmd() *cobra.Command {
	var endpoint string
	var note string
	var def bool
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a new context",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if endpoint == "" {
				return die(exitcodes.ValidationError, "required flag: --endpoint")
			}
			cfg, err := store.Load()
			if err != nil {
				return die(exitcodes.Unknown, "failed to read config")
			}
			name := args[0]
			if cfg.Contexts == nil {
				cfg.Contexts = map[string]store.Context{}
			}
			cfg.Contexts[name] = store.Context{Endpoint: endpoint, Note: note}
			if def || cfg.Current == "" {
				cfg.Current = name
			}
			if err := store.Save(cfg); err != nil {
				return die(exitcodes.Unknown, "failed to save config")
			}
			if wantJSON() {
				return printJSON(map[string]any{"name": name, "endpoint": endpoint, "current": cfg.Current == name})
			}
			fmt.Printf("Created context %q -> %s\n", name, endpoint)
			return nil
		},
	}
	cmd.Flags().StringVar(&endpoint, "endpoint", "", "API endpoint (e.g., https://harbor.example)")
	cmd.Flags().StringVar(&note, "note", "", "Optional note")
	cmd.Flags().BoolVar(&def, "set-default", false, "Set as default context")
	return cmd
}

func newContextUseCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "use <name>",
		Short: "Switch current context",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := store.Load()
			if err != nil {
				return die(exitcodes.Unknown, "failed to read config")
			}
			name := args[0]
			if _, ok := cfg.Contexts[name]; !ok {
				return die(exitcodes.ValidationError, "unknown context: "+name)
			}
			cfg.Current = name
			if err := store.Save(cfg); err != nil {
				return die(exitcodes.Unknown, "failed to save config")
			}
			if wantJSON() {
				return printJSON(map[string]any{"current": name})
			}
			fmt.Printf("Now using context %q\n", name)
			return nil
		},
	}
}
