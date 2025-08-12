package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

type table struct {
	headers []string
	rows    [][]string
}

func newTable(headers ...string) *table {
	return &table{headers: headers}
}

func (t *table) AddRow(cols ...string) {
	t.rows = append(t.rows, cols)
}

func (t *table) Render() {
	w := make([]int, len(t.headers))
	for i, h := range t.headers {
		w[i] = len(h)
	}
	for _, r := range t.rows {
		for i, c := range r {
			if len(c) > w[i] {
				w[i] = len(c)
			}
		}
	}
	// headers
	var parts []string
	for i, h := range t.headers {
		parts = append(parts, pad(h, w[i]))
	}
	fmt.Println(strings.Join(parts, "  "))
	// underline
	for i := range t.headers {
		fmt.Print(strings.Repeat("-", w[i]))
		if i < len(t.headers)-1 {
			fmt.Print("  ")
		}
	}
	fmt.Println()
	// rows
	for _, r := range t.rows {
		parts = parts[:0]
		for i, c := range r {
			parts = append(parts, pad(c, w[i]))
		}
		fmt.Println(strings.Join(parts, "  "))
	}
}

func pad(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

// FalseDefault is a tiny helper to document defaults in flags.
func FalseDefault() bool { return false }
