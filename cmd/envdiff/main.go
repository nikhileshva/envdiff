package main

import (
	"fmt"
	"os"

	"github.com/nikhileshva/envdiff/internal/diff"
	"github.com/nikhileshva/envdiff/internal/merge"
	"github.com/nikhileshva/envdiff/internal/output"
	"github.com/nikhileshva/envdiff/pkg/envfile"
	"github.com/spf13/cobra"
)

var version = "dev"

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "envdiff",
	Short: "Compare, merge, and sync .env files",
	Long: `envdiff is a CLI tool for comparing, merging, and syncing .env files
across environments. It helps solve "works on my machine" issues by
highlighting missing keys, showing differences, and generating templates.`,
	Version: version,
}

func init() {
	rootCmd.AddCommand(diffCmd)
	rootCmd.AddCommand(mergeCmd)
	rootCmd.AddCommand(syncCmd)
	rootCmd.AddCommand(templateCmd)
	rootCmd.AddCommand(lintCmd)
}

// Diff command
var (
	diffShowValues bool
	diffFormat     string
	diffStrict     bool
)

var diffCmd = &cobra.Command{
	Use:   "diff <source> <target>",
	Short: "Compare two env files",
	Long: `Compare two env files and show the differences.

Shows which keys are missing, extra, or have different values.`,
	Example: `  envdiff diff .env .env.example
  envdiff diff .env .env.production --show-values
  envdiff diff .env .env.staging --format json`,
	Args: cobra.ExactArgs(2),
	RunE: runDiff,
}

func init() {
	diffCmd.Flags().BoolVar(&diffShowValues, "show-values", false, "Show actual values (use with caution)")
	diffCmd.Flags().StringVar(&diffFormat, "format", "text", "Output format: text, json, table")
	diffCmd.Flags().BoolVar(&diffStrict, "strict", false, "Exit with code 1 if any differences found")
}

func runDiff(cmd *cobra.Command, args []string) error {
	result, err := diff.Compare(args[0], args[1])
	if err != nil {
		return err
	}

	opts := output.Options{
		ShowValues: diffShowValues,
		Format:     diffFormat,
	}

	output.PrintDiff(result, opts)

	if diffStrict && (len(result.Missing) > 0 || len(result.Extra) > 0 || len(result.Different) > 0) {
		os.Exit(1)
	}

	return nil
}

// Merge command
var (
	mergeOutput   string
	mergeStrategy string
)

var mergeCmd = &cobra.Command{
	Use:   "merge <source> <target>",
	Short: "Merge two env files",
	Long: `Merge two env files into one.

By default, source values take precedence for keys that exist in both files.`,
	Example: `  envdiff merge .env.local .env.example -o .env
  envdiff merge .env .env.production --strategy target-wins`,
	Args: cobra.ExactArgs(2),
	RunE: runMerge,
}

func init() {
	mergeCmd.Flags().StringVarP(&mergeOutput, "output", "o", "", "Output file (default: stdout)")
	mergeCmd.Flags().StringVar(&mergeStrategy, "strategy", "source-wins", "Merge strategy: source-wins, target-wins")
}

func runMerge(cmd *cobra.Command, args []string) error {
	strategy := envfile.SourceWins
	if mergeStrategy == "target-wins" {
		strategy = envfile.TargetWins
	}

	merged, err := merge.MergeFiles(args[0], args[1], strategy)
	if err != nil {
		return err
	}

	if mergeOutput == "" {
		return envfile.WriteToWriter(merged, os.Stdout)
	}

	return envfile.Write(merged, mergeOutput)
}

// Sync command
var (
	syncPlaceholder string
	syncDryRun      bool
)

var syncCmd = &cobra.Command{
	Use:   "sync <source> <target>",
	Short: "Add missing keys from source to target",
	Long: `Sync adds any keys that exist in source but are missing from target.

Existing keys in target are not modified.`,
	Example: `  envdiff sync .env.example .env
  envdiff sync .env.example .env --placeholder "TODO"
  envdiff sync .env.example .env --dry-run`,
	Args: cobra.ExactArgs(2),
	RunE: runSync,
}

func init() {
	syncCmd.Flags().StringVar(&syncPlaceholder, "placeholder", "", "Placeholder value for new keys")
	syncCmd.Flags().BoolVar(&syncDryRun, "dry-run", false, "Show what would be added without making changes")
}

func runSync(cmd *cobra.Command, args []string) error {
	source, err := envfile.Parse(args[0])
	if err != nil {
		return fmt.Errorf("parsing source: %w", err)
	}

	target, err := envfile.Parse(args[1])
	if err != nil {
		return fmt.Errorf("parsing target: %w", err)
	}

	result := envfile.Diff(source, target)

	if len(result.Missing) == 0 {
		fmt.Println("Target is already in sync with source.")
		return nil
	}

	if syncDryRun {
		fmt.Println("Would add the following keys:")
		for _, entry := range result.Missing {
			fmt.Printf("  + %s\n", entry.Key)
		}
		return nil
	}

	// Add missing entries to target
	for _, entry := range result.Missing {
		newEntry := entry
		if syncPlaceholder != "" {
			newEntry.Value = syncPlaceholder
		}
		newEntry.Line = len(target.Entries) + 1
		target.Entries = append(target.Entries, newEntry)
	}

	if err := envfile.Write(target, args[1]); err != nil {
		return fmt.Errorf("writing target: %w", err)
	}

	fmt.Printf("Added %d keys to %s\n", len(result.Missing), args[1])
	return nil
}

// Template command
var (
	templateOutput   string
	templateKeep     []string
	templateComments bool
)

var templateCmd = &cobra.Command{
	Use:   "template <source>",
	Short: "Generate an env template with values removed",
	Long: `Generate a template file from an existing env file.

Values are stripped unless the key is specified with --keep.`,
	Example: `  envdiff template .env -o .env.example
  envdiff template .env --keep APP_ENV,LOG_LEVEL`,
	Args: cobra.ExactArgs(1),
	RunE: runTemplate,
}

func init() {
	templateCmd.Flags().StringVarP(&templateOutput, "output", "o", "", "Output file (default: stdout)")
	templateCmd.Flags().StringSliceVar(&templateKeep, "keep", nil, "Keys to preserve values for")
	templateCmd.Flags().BoolVar(&templateComments, "preserve-comments", false, "Preserve inline comments")
}

func runTemplate(cmd *cobra.Command, args []string) error {
	source, err := envfile.Parse(args[0])
	if err != nil {
		return fmt.Errorf("parsing source: %w", err)
	}

	template := envfile.Template(source, templateKeep)

	if templateOutput == "" {
		return envfile.WriteToWriter(template, os.Stdout)
	}

	if err := envfile.Write(template, templateOutput); err != nil {
		return fmt.Errorf("writing template: %w", err)
	}

	fmt.Printf("Generated template at %s\n", templateOutput)
	return nil
}

// Lint command
var lintStrict bool

var lintCmd = &cobra.Command{
	Use:   "lint <file>",
	Short: "Validate an env file",
	Long: `Lint checks an env file for common issues:
- Duplicate keys
- Empty values
- Invalid key names`,
	Example: `  envdiff lint .env
  envdiff lint .env --strict`,
	Args: cobra.ExactArgs(1),
	RunE: runLint,
}

func init() {
	lintCmd.Flags().BoolVar(&lintStrict, "strict", false, "Treat warnings as errors")
}

func runLint(cmd *cobra.Command, args []string) error {
	env, err := envfile.Parse(args[0])
	if err != nil {
		return fmt.Errorf("parsing file: %w", err)
	}

	result := envfile.Lint(env)

	hasIssues := false

	if len(result.Errors) > 0 {
		hasIssues = true
		fmt.Println("Errors:")
		for _, issue := range result.Errors {
			fmt.Printf("  line %d: %s - %s\n", issue.Line, issue.Key, issue.Message)
		}
	}

	if len(result.Warnings) > 0 {
		if lintStrict {
			hasIssues = true
		}
		fmt.Println("Warnings:")
		for _, issue := range result.Warnings {
			fmt.Printf("  line %d: %s - %s\n", issue.Line, issue.Key, issue.Message)
		}
	}

	if !hasIssues {
		fmt.Printf("%s: OK (%d entries)\n", args[0], len(env.Entries))
	} else if lintStrict || len(result.Errors) > 0 {
		os.Exit(1)
	}

	return nil
}
