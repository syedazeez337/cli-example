package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	output   string
	quiet    bool
	noColor  bool
	verbose  bool
	noInput  bool
)

func Execute() {
	root := newRootCmd()
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clixray",
		Short: "CLIXRay demo CLI — shows great CLI UX patterns (doctor, outputs, contexts)",
		Long:  "CLIXRay demo CLI — a dummy CLI to demonstrate best-practice UX: doctor, output contracts, exit codes, contexts, and completions.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.PersistentFlags().StringVarP(&output, "output", "o", "", "Output format: json|table (default: table if TTY, json if not)")
	cmd.PersistentFlags().BoolVar(&quiet, "quiet", false, "Quiet mode (suppress progress output)")
	cmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable ANSI colors even if TTY")
	cmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "Verbose logging")
	cmd.PersistentFlags().BoolVar(&noInput, "no-input", false, "Non-interactive mode; fail if input is required")
	
	// subcommands
	cmd.AddCommand(newCompletionCmd(cmd))
	cmd.AddCommand(newContextCmd())
	cmd.AddCommand(newDoctorCmd())
	cmd.AddCommand(newFuncCmd())
	cmd.AddCommand(newHarborCmd())

	cmd.Example = `  # Show diagnostics in JSON
  clixray doctor --output json

  # Create and select a context
  clixray context create prod --endpoint https://harbor.example --set-default
  clixray context list --output table

  # Simulate Knative func status in JSON
  clixray func status --output json

  # Simulate Harbor projects list as a table
  clixray harbor projects list --output table
`
	return cmd
}

func wantJSON() bool {
	// If user asked for json explicitly, do json.
	if output == "json" {
		return true
	}
	// If explicitly set to table, don't do json.
	if output == "table" {
		return false
	}
	// Default to json when not a TTY (very rough heuristic).
	fi, _ := os.Stdout.Stat()
	if (fi.Mode() & os.ModeCharDevice) == 0 {
		return true
	}
	return false
}

func die(code int, msg string) error {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(code)
	return nil
}
