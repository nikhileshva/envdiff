// Package envfile provides types and functions for parsing,
// comparing, and manipulating .env files.
package envfile

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
)

// Entry represents a key-value pair in an env file.
type Entry struct {
	Key       string
	Value     string
	Line      int
	Comment   string // inline comment after the value
	Quoted    bool
	QuoteChar rune // '"' or '\''
}

// EnvFile represents a parsed .env file.
type EnvFile struct {
	Path    string
	Entries []Entry
	// RawLines preserves original file content for comments/blanks
	RawLines []string
}

// DiffResult represents the comparison between two env files.
type DiffResult struct {
	Source    string
	Target    string
	Missing   []Entry     // keys in source but not in target
	Extra     []Entry     // keys in target but not in source
	Different []EntryDiff // keys present in both with different values
	Identical []Entry     // keys with same values
}

// EntryDiff represents a key that exists in both files with different values.
type EntryDiff struct {
	Key         string
	SourceValue string
	TargetValue string
	SourceLine  int
	TargetLine  int
}

// MergeStrategy defines how conflicts are resolved during merge.
type MergeStrategy int

const (
	// SourceWins keeps source value when both files have the key.
	SourceWins MergeStrategy = iota
	// TargetWins keeps target value when both files have the key.
	TargetWins
)

var (
	// keyPattern matches valid env variable names.
	keyPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
	// linePattern matches KEY=VALUE with optional quotes and comments.
	linePattern = regexp.MustCompile(`^([a-zA-Z_][a-zA-Z0-9_]*)\s*=\s*(.*)$`)
)

// Parse reads and parses an env file from the given path.
func Parse(path string) (*EnvFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	return ParseReader(f, path)
}

// ParseReader parses an env file from an io.Reader.
func ParseReader(r io.Reader, path string) (*EnvFile, error) {
	env := &EnvFile{
		Path:     path,
		Entries:  make([]Entry, 0),
		RawLines: make([]string, 0),
	}

	scanner := bufio.NewScanner(r)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		env.RawLines = append(env.RawLines, line)

		// Skip empty lines and comments
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		entry, err := parseLine(trimmed, lineNum)
		if err != nil {
			// Skip malformed lines rather than failing
			continue
		}

		env.Entries = append(env.Entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	return env, nil
}

// parseLine parses a single KEY=VALUE line.
func parseLine(line string, lineNum int) (Entry, error) {
	matches := linePattern.FindStringSubmatch(line)
	if matches == nil {
		return Entry{}, fmt.Errorf("invalid format at line %d", lineNum)
	}

	key := matches[1]
	rawValue := matches[2]

	entry := Entry{
		Key:  key,
		Line: lineNum,
	}

	// Parse value (handle quotes and inline comments)
	value, comment, quoted, quoteChar := parseValue(rawValue)
	entry.Value = value
	entry.Comment = comment
	entry.Quoted = quoted
	entry.QuoteChar = quoteChar

	return entry, nil
}

// parseValue extracts the value, handling quotes and inline comments.
func parseValue(raw string) (value, comment string, quoted bool, quoteChar rune) {
	raw = strings.TrimSpace(raw)

	if len(raw) == 0 {
		return "", "", false, 0
	}

	// Check for quoted value
	if raw[0] == '"' || raw[0] == '\'' {
		quoteChar = rune(raw[0])
		quoted = true

		// Find closing quote
		endIdx := strings.Index(raw[1:], string(quoteChar))
		if endIdx == -1 {
			// No closing quote, take everything
			return raw[1:], "", true, quoteChar
		}

		value = raw[1 : endIdx+1]
		rest := strings.TrimSpace(raw[endIdx+2:])

		// Check for inline comment
		if strings.HasPrefix(rest, "#") {
			comment = strings.TrimSpace(rest[1:])
		}

		return value, comment, true, quoteChar
	}

	// Unquoted value - comment starts at #
	if idx := strings.Index(raw, " #"); idx != -1 {
		value = strings.TrimSpace(raw[:idx])
		comment = strings.TrimSpace(raw[idx+2:])
		return value, comment, false, 0
	}

	return raw, "", false, 0
}

// Get returns the value for a key, or empty string if not found.
func (e *EnvFile) Get(key string) string {
	for _, entry := range e.Entries {
		if entry.Key == key {
			return entry.Value
		}
	}
	return ""
}

// Has returns true if the key exists in the env file.
func (e *EnvFile) Has(key string) bool {
	for _, entry := range e.Entries {
		if entry.Key == key {
			return true
		}
	}
	return false
}

// Keys returns all keys in the env file.
func (e *EnvFile) Keys() []string {
	keys := make([]string, len(e.Entries))
	for i, entry := range e.Entries {
		keys[i] = entry.Key
	}
	return keys
}

// Diff compares source to target and returns the differences.
func Diff(source, target *EnvFile) *DiffResult {
	result := &DiffResult{
		Source:    source.Path,
		Target:    target.Path,
		Missing:   make([]Entry, 0),
		Extra:     make([]Entry, 0),
		Different: make([]EntryDiff, 0),
		Identical: make([]Entry, 0),
	}

	// Build map of target entries for quick lookup
	targetMap := make(map[string]Entry)
	for _, entry := range target.Entries {
		targetMap[entry.Key] = entry
	}

	// Build map of source entries
	sourceMap := make(map[string]Entry)
	for _, entry := range source.Entries {
		sourceMap[entry.Key] = entry
	}

	// Check each source entry against target
	for _, srcEntry := range source.Entries {
		if tgtEntry, exists := targetMap[srcEntry.Key]; exists {
			if srcEntry.Value == tgtEntry.Value {
				result.Identical = append(result.Identical, srcEntry)
			} else {
				result.Different = append(result.Different, EntryDiff{
					Key:         srcEntry.Key,
					SourceValue: srcEntry.Value,
					TargetValue: tgtEntry.Value,
					SourceLine:  srcEntry.Line,
					TargetLine:  tgtEntry.Line,
				})
			}
		} else {
			result.Missing = append(result.Missing, srcEntry)
		}
	}

	// Find extra keys in target
	for _, tgtEntry := range target.Entries {
		if _, exists := sourceMap[tgtEntry.Key]; !exists {
			result.Extra = append(result.Extra, tgtEntry)
		}
	}

	return result
}

// Merge combines two env files using the specified strategy.
func Merge(source, target *EnvFile, strategy MergeStrategy) *EnvFile {
	merged := &EnvFile{
		Path:    "merged",
		Entries: make([]Entry, 0),
	}

	// Build maps
	sourceMap := make(map[string]Entry)
	for _, entry := range source.Entries {
		sourceMap[entry.Key] = entry
	}

	targetMap := make(map[string]Entry)
	for _, entry := range target.Entries {
		targetMap[entry.Key] = entry
	}

	// Collect all unique keys
	allKeys := make(map[string]bool)
	for _, e := range source.Entries {
		allKeys[e.Key] = true
	}
	for _, e := range target.Entries {
		allKeys[e.Key] = true
	}

	// Sort keys for consistent output
	keys := make([]string, 0, len(allKeys))
	for k := range allKeys {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Merge based on strategy
	for _, key := range keys {
		srcEntry, inSource := sourceMap[key]
		tgtEntry, inTarget := targetMap[key]

		var entry Entry
		switch {
		case inSource && !inTarget:
			entry = srcEntry
		case !inSource && inTarget:
			entry = tgtEntry
		case inSource && inTarget:
			if strategy == SourceWins {
				entry = srcEntry
			} else {
				entry = tgtEntry
			}
		}
		entry.Line = len(merged.Entries) + 1
		merged.Entries = append(merged.Entries, entry)
	}

	return merged
}

// Template creates a template from an env file with values removed.
// safeKeys are keys whose values should be preserved.
func Template(source *EnvFile, safeKeys []string) *EnvFile {
	template := &EnvFile{
		Path:    source.Path + ".example",
		Entries: make([]Entry, len(source.Entries)),
	}

	safeSet := make(map[string]bool)
	for _, k := range safeKeys {
		safeSet[k] = true
	}

	for i, entry := range source.Entries {
		newEntry := Entry{
			Key:       entry.Key,
			Line:      entry.Line,
			Comment:   entry.Comment,
			Quoted:    entry.Quoted,
			QuoteChar: entry.QuoteChar,
		}

		if safeSet[entry.Key] {
			newEntry.Value = entry.Value
		} else {
			newEntry.Value = ""
		}

		template.Entries[i] = newEntry
	}

	return template
}

// Write writes an env file to the specified path.
func Write(env *EnvFile, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating file: %w", err)
	}
	defer f.Close()

	return WriteToWriter(env, f)
}

// WriteToWriter writes an env file to an io.Writer.
func WriteToWriter(env *EnvFile, w io.Writer) error {
	for _, entry := range env.Entries {
		line := formatEntry(entry)
		if _, err := fmt.Fprintln(w, line); err != nil {
			return fmt.Errorf("writing entry: %w", err)
		}
	}
	return nil
}

// formatEntry formats an entry as a string.
func formatEntry(entry Entry) string {
	var sb strings.Builder

	sb.WriteString(entry.Key)
	sb.WriteString("=")

	if entry.Quoted {
		sb.WriteRune(entry.QuoteChar)
		sb.WriteString(entry.Value)
		sb.WriteRune(entry.QuoteChar)
	} else {
		sb.WriteString(entry.Value)
	}

	if entry.Comment != "" {
		sb.WriteString(" # ")
		sb.WriteString(entry.Comment)
	}

	return sb.String()
}

// LintResult contains validation issues found in an env file.
type LintResult struct {
	Errors   []LintIssue
	Warnings []LintIssue
}

// LintIssue represents a single validation issue.
type LintIssue struct {
	Line    int
	Key     string
	Message string
}

// Lint validates an env file and returns any issues found.
func Lint(env *EnvFile) *LintResult {
	result := &LintResult{
		Errors:   make([]LintIssue, 0),
		Warnings: make([]LintIssue, 0),
	}

	// Check for duplicate keys
	seen := make(map[string]int)
	for _, entry := range env.Entries {
		if prevLine, exists := seen[entry.Key]; exists {
			result.Errors = append(result.Errors, LintIssue{
				Line:    entry.Line,
				Key:     entry.Key,
				Message: fmt.Sprintf("duplicate key (first defined on line %d)", prevLine),
			})
		}
		seen[entry.Key] = entry.Line

		// Check for empty values
		if entry.Value == "" {
			result.Warnings = append(result.Warnings, LintIssue{
				Line:    entry.Line,
				Key:     entry.Key,
				Message: "empty value",
			})
		}
	}

	return result
}
