// Package output provides formatting for diff results.
package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/nikhileshva/envdiff/pkg/envfile"
)

// Options controls output formatting.
type Options struct {
	ShowValues bool
	Format     string // text, json, table
}

// PrintDiff outputs a diff result in the specified format.
func PrintDiff(result *envfile.DiffResult, opts Options) {
	switch opts.Format {
	case "json":
		printJSON(result, opts)
	case "table":
		printTable(result, opts)
	default:
		printText(result, opts)
	}
}

func printText(result *envfile.DiffResult, opts Options) {
	red := color.New(color.FgRed).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	cyan := color.New(color.FgCyan).SprintFunc()

	fmt.Printf("Comparing %s → %s\n\n", cyan(result.Source), cyan(result.Target))

	if len(result.Missing) > 0 {
		fmt.Printf("%s\n", red("Missing in "+result.Target+":"))
		for _, entry := range result.Missing {
			if opts.ShowValues && entry.Value != "" {
				fmt.Printf("  %s %s=%s (line %d)\n", red("-"), entry.Key, maskValue(entry.Value, opts.ShowValues), entry.Line)
			} else {
				fmt.Printf("  %s %s (line %d)\n", red("-"), entry.Key, entry.Line)
			}
		}
		fmt.Println()
	}

	if len(result.Extra) > 0 {
		fmt.Printf("%s\n", green("Extra in "+result.Target+":"))
		for _, entry := range result.Extra {
			if opts.ShowValues && entry.Value != "" {
				fmt.Printf("  %s %s=%s (line %d)\n", green("+"), entry.Key, maskValue(entry.Value, opts.ShowValues), entry.Line)
			} else {
				fmt.Printf("  %s %s (line %d)\n", green("+"), entry.Key, entry.Line)
			}
		}
		fmt.Println()
	}

	if len(result.Different) > 0 {
		fmt.Printf("%s\n", yellow("Different values:"))
		for _, diff := range result.Different {
			if opts.ShowValues {
				fmt.Printf("  %s %s: %q → %q (lines %d, %d)\n",
					yellow("~"), diff.Key,
					maskValue(diff.SourceValue, opts.ShowValues),
					maskValue(diff.TargetValue, opts.ShowValues),
					diff.SourceLine, diff.TargetLine)
			} else {
				fmt.Printf("  %s %s (lines %d, %d)\n", yellow("~"), diff.Key, diff.SourceLine, diff.TargetLine)
			}
		}
		fmt.Println()
	}

	// Summary
	fmt.Printf("Summary: %s missing, %s extra, %s different, %d identical\n",
		red(fmt.Sprintf("%d", len(result.Missing))),
		green(fmt.Sprintf("%d", len(result.Extra))),
		yellow(fmt.Sprintf("%d", len(result.Different))),
		len(result.Identical))
}

func printJSON(result *envfile.DiffResult, opts Options) {
	type jsonEntry struct {
		Key   string `json:"key"`
		Value string `json:"value,omitempty"`
		Line  int    `json:"line"`
	}

	type jsonDiff struct {
		Key         string `json:"key"`
		SourceValue string `json:"source_value,omitempty"`
		TargetValue string `json:"target_value,omitempty"`
		SourceLine  int    `json:"source_line"`
		TargetLine  int    `json:"target_line"`
	}

	type jsonOutput struct {
		Source    string      `json:"source"`
		Target    string      `json:"target"`
		Missing   []jsonEntry `json:"missing"`
		Extra     []jsonEntry `json:"extra"`
		Different []jsonDiff  `json:"different"`
		Summary   struct {
			Missing   int `json:"missing"`
			Extra     int `json:"extra"`
			Different int `json:"different"`
			Identical int `json:"identical"`
		} `json:"summary"`
	}

	out := jsonOutput{
		Source:  result.Source,
		Target:  result.Target,
		Missing: make([]jsonEntry, 0, len(result.Missing)),
		Extra:   make([]jsonEntry, 0, len(result.Extra)),
	}

	for _, e := range result.Missing {
		entry := jsonEntry{Key: e.Key, Line: e.Line}
		if opts.ShowValues {
			entry.Value = e.Value
		}
		out.Missing = append(out.Missing, entry)
	}

	for _, e := range result.Extra {
		entry := jsonEntry{Key: e.Key, Line: e.Line}
		if opts.ShowValues {
			entry.Value = e.Value
		}
		out.Extra = append(out.Extra, entry)
	}

	for _, d := range result.Different {
		diff := jsonDiff{
			Key:        d.Key,
			SourceLine: d.SourceLine,
			TargetLine: d.TargetLine,
		}
		if opts.ShowValues {
			diff.SourceValue = d.SourceValue
			diff.TargetValue = d.TargetValue
		}
		out.Different = append(out.Different, diff)
	}

	out.Summary.Missing = len(result.Missing)
	out.Summary.Extra = len(result.Extra)
	out.Summary.Different = len(result.Different)
	out.Summary.Identical = len(result.Identical)

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(out)
}

func printTable(result *envfile.DiffResult, opts Options) {
	red := color.New(color.FgRed).SprintFunc()
	green := color.New(color.FgGreen).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()

	// Header
	fmt.Printf("%-30s %-10s %-20s %-20s\n", "KEY", "STATUS", result.Source, result.Target)
	fmt.Println(strings.Repeat("-", 80))

	// Missing
	for _, entry := range result.Missing {
		srcVal := maskValue(entry.Value, opts.ShowValues)
		fmt.Printf("%-30s %-10s %-20s %-20s\n", entry.Key, red("MISSING"), truncate(srcVal, 20), "-")
	}

	// Extra
	for _, entry := range result.Extra {
		tgtVal := maskValue(entry.Value, opts.ShowValues)
		fmt.Printf("%-30s %-10s %-20s %-20s\n", entry.Key, green("EXTRA"), "-", truncate(tgtVal, 20))
	}

	// Different
	for _, diff := range result.Different {
		srcVal := maskValue(diff.SourceValue, opts.ShowValues)
		tgtVal := maskValue(diff.TargetValue, opts.ShowValues)
		fmt.Printf("%-30s %-10s %-20s %-20s\n", diff.Key, yellow("CHANGED"), truncate(srcVal, 20), truncate(tgtVal, 20))
	}

	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("Total: %d missing, %d extra, %d different, %d identical\n",
		len(result.Missing), len(result.Extra), len(result.Different), len(result.Identical))
}

func maskValue(value string, show bool) string {
	if !show || value == "" {
		return "***"
	}
	return value
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
