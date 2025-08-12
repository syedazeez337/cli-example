package cli

import (
	"errors"
	"fmt"
	"net/url"
	"time"

	"clixray-demo/internal/exitcodes"
	"clixray-demo/internal/store"
	"github.com/spf13/cobra"
)

type checkResult struct {
	ID         string   `json:"id"`
	Status     string   `json:"status"` // pass|warn|fail
	Detail     string   `json:"detail,omitempty"`
	Remediation []string `json:"remediation,omitempty"`
	ExitCode   int      `json:"exit_code,omitempty"`
}

func newDoctorCmd() *cobra.Command {
	var strict bool
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Run environment checks and print remediation steps",
		RunE: func(cmd *cobra.Command, args []string) error {
			results := runDoctorChecks()
			pass, warn, fail := 0, 0, 0
			maxCode := 0
			for _, r := range results {
				switch r.Status {
				case "pass":
					pass++
				case "warn":
					warn++
				case "fail":
					fail++
					if r.ExitCode > maxCode {
						maxCode = r.ExitCode
					}
				}
			}
			if wantJSON() {
				return printJSON(map[string]any{
					"version": "1",
					"summary": map[string]int{"pass": pass, "warn": warn, "fail": fail},
					"checks":  results,
					"generated_at": time.Now().Format(time.RFC3339),
				})
			}
			fmt.Printf("Doctor summary: %d pass, %d warn, %d fail\n\n", pass, warn, fail)
			for _, r := range results {
				icon := "✔"
				if r.Status == "warn" { icon = "!" }
				if r.Status == "fail" { icon = "✖" }
				fmt.Printf("%s %s: %s\n", icon, r.ID, r.Status)
				if r.Detail != "" {
					fmt.Printf("   %s\n", r.Detail)
				}
				if len(r.Remediation) > 0 {
					fmt.Printf("   Fix:\n")
					for _, step := range r.Remediation {
						fmt.Printf("     - %s\n", step)
					}
				}
			}
			if strict && fail > 0 {
				return die(maxCode, "doctor found failures")
			}
			if fail > 0 {
				// Non-strict: still exit nonzero to be CI-friendly
				return die(maxCode, "doctor found failures")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&strict, "strict", false, "Exit non-zero on any failure (default true; this flag kept for demo parity)")
	return cmd
}

func runDoctorChecks() []checkResult {
	var out []checkResult
	cfg, err := store.Load()
	if err != nil {
		out = append(out, checkResult{ID: "config.load", Status: "fail", Detail: err.Error(), Remediation: []string{"check file permissions of ~/.clixray/config.yaml"}, ExitCode: exitcodes.Unknown})
		return out
	}
	// Check 1: context present
	if cfg.Current == "" {
		out = append(out, checkResult{
			ID: "context.present", Status: "fail",
			Detail: "no current context set",
			Remediation: []string{"clixray context create dev --endpoint https://example --set-default", "clixray context list"},
			ExitCode: exitcodes.ValidationError,
		})
	} else {
		out = append(out, checkResult{ID: "context.present", Status: "pass", Detail: "current="+cfg.Current})
		// validate endpoint URL
		ctx := cfg.Contexts[cfg.Current]
		if err := mustURL(ctx.Endpoint); err != nil {
			out = append(out, checkResult{
				ID: "endpoint.valid_url", Status: "fail",
				Detail: "endpoint is not a valid URL: "+err.Error(),
				Remediation: []string{"set a valid https URL", fmt.Sprintf("clixray context create %s --endpoint https://harbor.example --set-default", cfg.Current)},
				ExitCode: exitcodes.ValidationError,
			})
		} else {
			out = append(out, checkResult{ID: "endpoint.valid_url", Status: "pass"})
		}
	}
	// More checks could be added (TLS, auth), but this is a demo.
	return out
}

func mustURL(s string) error {
	if s == "" {
		return errors.New("empty")
	}
	u, err := url.Parse(s)
	if err != nil {
		return err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("unsupported scheme (want http/https)")
	}
	if u.Host == "" {
		return errors.New("missing host")
	}
	return nil
}
