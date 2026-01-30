package envfile

import (
	"strings"
	"testing"
)

func TestParseReader(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Entry
	}{
		{
			name:  "simple key-value",
			input: "FOO=bar",
			expected: []Entry{
				{Key: "FOO", Value: "bar", Line: 1},
			},
		},
		{
			name:  "multiple entries",
			input: "FOO=bar\nBAZ=qux",
			expected: []Entry{
				{Key: "FOO", Value: "bar", Line: 1},
				{Key: "BAZ", Value: "qux", Line: 2},
			},
		},
		{
			name:  "with comments",
			input: "# This is a comment\nFOO=bar",
			expected: []Entry{
				{Key: "FOO", Value: "bar", Line: 2},
			},
		},
		{
			name:  "empty lines",
			input: "FOO=bar\n\nBAZ=qux",
			expected: []Entry{
				{Key: "FOO", Value: "bar", Line: 1},
				{Key: "BAZ", Value: "qux", Line: 3},
			},
		},
		{
			name:  "quoted values double",
			input: `FOO="bar baz"`,
			expected: []Entry{
				{Key: "FOO", Value: "bar baz", Line: 1, Quoted: true, QuoteChar: '"'},
			},
		},
		{
			name:  "quoted values single",
			input: `FOO='bar baz'`,
			expected: []Entry{
				{Key: "FOO", Value: "bar baz", Line: 1, Quoted: true, QuoteChar: '\''},
			},
		},
		{
			name:  "inline comment",
			input: `FOO="bar" # this is a comment`,
			expected: []Entry{
				{Key: "FOO", Value: "bar", Line: 1, Quoted: true, QuoteChar: '"', Comment: "this is a comment"},
			},
		},
		{
			name:  "empty value",
			input: "FOO=",
			expected: []Entry{
				{Key: "FOO", Value: "", Line: 1},
			},
		},
		{
			name:  "spaces around equals",
			input: "FOO = bar",
			expected: []Entry{
				{Key: "FOO", Value: "bar", Line: 1},
			},
		},
		{
			name:  "underscore in key",
			input: "DATABASE_URL=postgres://localhost",
			expected: []Entry{
				{Key: "DATABASE_URL", Value: "postgres://localhost", Line: 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env, err := ParseReader(strings.NewReader(tt.input), "test")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(env.Entries) != len(tt.expected) {
				t.Fatalf("expected %d entries, got %d", len(tt.expected), len(env.Entries))
			}

			for i, exp := range tt.expected {
				got := env.Entries[i]
				if got.Key != exp.Key {
					t.Errorf("entry %d: expected key %q, got %q", i, exp.Key, got.Key)
				}
				if got.Value != exp.Value {
					t.Errorf("entry %d: expected value %q, got %q", i, exp.Value, got.Value)
				}
				if got.Line != exp.Line {
					t.Errorf("entry %d: expected line %d, got %d", i, exp.Line, got.Line)
				}
				if got.Quoted != exp.Quoted {
					t.Errorf("entry %d: expected quoted %v, got %v", i, exp.Quoted, got.Quoted)
				}
				if got.QuoteChar != exp.QuoteChar {
					t.Errorf("entry %d: expected quote char %q, got %q", i, exp.QuoteChar, got.QuoteChar)
				}
				if got.Comment != exp.Comment {
					t.Errorf("entry %d: expected comment %q, got %q", i, exp.Comment, got.Comment)
				}
			}
		})
	}
}

func TestDiff(t *testing.T) {
	source := &EnvFile{
		Path: "source",
		Entries: []Entry{
			{Key: "A", Value: "1", Line: 1},
			{Key: "B", Value: "2", Line: 2},
			{Key: "C", Value: "3", Line: 3},
		},
	}

	target := &EnvFile{
		Path: "target",
		Entries: []Entry{
			{Key: "A", Value: "1", Line: 1},  // identical
			{Key: "B", Value: "X", Line: 2},  // different
			{Key: "D", Value: "4", Line: 3},  // extra
		},
	}

	result := Diff(source, target)

	if len(result.Missing) != 1 || result.Missing[0].Key != "C" {
		t.Errorf("expected C to be missing, got %v", result.Missing)
	}

	if len(result.Extra) != 1 || result.Extra[0].Key != "D" {
		t.Errorf("expected D to be extra, got %v", result.Extra)
	}

	if len(result.Different) != 1 || result.Different[0].Key != "B" {
		t.Errorf("expected B to be different, got %v", result.Different)
	}

	if len(result.Identical) != 1 || result.Identical[0].Key != "A" {
		t.Errorf("expected A to be identical, got %v", result.Identical)
	}
}

func TestMerge(t *testing.T) {
	source := &EnvFile{
		Path: "source",
		Entries: []Entry{
			{Key: "A", Value: "source-a", Line: 1},
			{Key: "B", Value: "source-b", Line: 2},
		},
	}

	target := &EnvFile{
		Path: "target",
		Entries: []Entry{
			{Key: "B", Value: "target-b", Line: 1},
			{Key: "C", Value: "target-c", Line: 2},
		},
	}

	t.Run("source wins", func(t *testing.T) {
		merged := Merge(source, target, SourceWins)

		expected := map[string]string{
			"A": "source-a",
			"B": "source-b",
			"C": "target-c",
		}

		for _, e := range merged.Entries {
			if expected[e.Key] != e.Value {
				t.Errorf("expected %s=%s, got %s=%s", e.Key, expected[e.Key], e.Key, e.Value)
			}
		}
	})

	t.Run("target wins", func(t *testing.T) {
		merged := Merge(source, target, TargetWins)

		expected := map[string]string{
			"A": "source-a",
			"B": "target-b",
			"C": "target-c",
		}

		for _, e := range merged.Entries {
			if expected[e.Key] != e.Value {
				t.Errorf("expected %s=%s, got %s=%s", e.Key, expected[e.Key], e.Key, e.Value)
			}
		}
	})
}

func TestTemplate(t *testing.T) {
	source := &EnvFile{
		Path: ".env",
		Entries: []Entry{
			{Key: "SECRET", Value: "mysecret", Line: 1},
			{Key: "APP_ENV", Value: "production", Line: 2},
			{Key: "API_KEY", Value: "abc123", Line: 3},
		},
	}

	template := Template(source, []string{"APP_ENV"})

	for _, e := range template.Entries {
		switch e.Key {
		case "APP_ENV":
			if e.Value != "production" {
				t.Errorf("expected APP_ENV to keep value, got %q", e.Value)
			}
		default:
			if e.Value != "" {
				t.Errorf("expected %s to have empty value, got %q", e.Key, e.Value)
			}
		}
	}
}

func TestLint(t *testing.T) {
	t.Run("duplicate keys", func(t *testing.T) {
		env := &EnvFile{
			Entries: []Entry{
				{Key: "FOO", Value: "1", Line: 1},
				{Key: "FOO", Value: "2", Line: 3},
			},
		}

		result := Lint(env)

		if len(result.Errors) != 1 {
			t.Errorf("expected 1 error, got %d", len(result.Errors))
		}
	})

	t.Run("empty values", func(t *testing.T) {
		env := &EnvFile{
			Entries: []Entry{
				{Key: "FOO", Value: "", Line: 1},
			},
		}

		result := Lint(env)

		if len(result.Warnings) != 1 {
			t.Errorf("expected 1 warning, got %d", len(result.Warnings))
		}
	})
}

func TestEnvFile_Get(t *testing.T) {
	env := &EnvFile{
		Entries: []Entry{
			{Key: "FOO", Value: "bar"},
			{Key: "BAZ", Value: "qux"},
		},
	}

	if v := env.Get("FOO"); v != "bar" {
		t.Errorf("expected bar, got %q", v)
	}

	if v := env.Get("MISSING"); v != "" {
		t.Errorf("expected empty, got %q", v)
	}
}

func TestEnvFile_Has(t *testing.T) {
	env := &EnvFile{
		Entries: []Entry{
			{Key: "FOO", Value: "bar"},
		},
	}

	if !env.Has("FOO") {
		t.Error("expected Has(FOO) to be true")
	}

	if env.Has("MISSING") {
		t.Error("expected Has(MISSING) to be false")
	}
}

func TestEnvFile_Keys(t *testing.T) {
	env := &EnvFile{
		Entries: []Entry{
			{Key: "FOO", Value: "1"},
			{Key: "BAR", Value: "2"},
			{Key: "BAZ", Value: "3"},
		},
	}

	keys := env.Keys()
	expected := []string{"FOO", "BAR", "BAZ"}

	if len(keys) != len(expected) {
		t.Fatalf("expected %d keys, got %d", len(expected), len(keys))
	}

	for i, k := range expected {
		if keys[i] != k {
			t.Errorf("expected key %d to be %q, got %q", i, k, keys[i])
		}
	}
}
