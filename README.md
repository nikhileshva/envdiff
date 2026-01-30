# envdiff

Compare, merge, and sync `.env` files across environments.

Solve "works on my machine" issues by highlighting missing keys, showing differences, and generating templates.

## Installation

```bash
go install github.com/nikhileshva/envdiff/cmd/envdiff@latest
```

Or build from source:

```bash
git clone https://github.com/nikhileshva/envdiff.git
cd envdiff
make install
```

## Usage

### Compare two env files

```bash
envdiff diff .env .env.example
```

Output:
```
Comparing .env → .env.example

Missing in .env.example:
  - DATABASE_URL (line 5)
  - REDIS_HOST (line 12)

Extra in .env.example:
  + NEW_FEATURE_FLAG (line 8)

Different values:
  ~ API_VERSION (lines 3, 3)

Summary: 2 missing, 1 extra, 1 different, 15 identical
```

Options:
- `--show-values` - Show actual values (use with caution for secrets)
- `--format json|table` - Change output format
- `--strict` - Exit with code 1 if any differences found (useful for CI)

### Merge env files

```bash
# Source values take precedence
envdiff merge .env.local .env.example -o .env

# Target values take precedence
envdiff merge .env .env.production --strategy target-wins
```

### Sync missing keys

```bash
# Add missing keys from example to your local env
envdiff sync .env.example .env

# Use placeholder values
envdiff sync .env.example .env --placeholder "CHANGE_ME"

# Preview changes
envdiff sync .env.example .env --dry-run
```

### Generate a template

```bash
# Create .env.example from .env (values stripped)
envdiff template .env -o .env.example

# Keep certain values (non-secrets)
envdiff template .env --keep APP_ENV,LOG_LEVEL
```

### Lint an env file

```bash
envdiff lint .env
```

Checks for:
- Duplicate keys
- Empty values
- Invalid key names

## Use Cases

### New Developer Setup

```bash
# Check what env vars you need
envdiff diff .env.example .env 2>/dev/null || \
  envdiff sync .env.example .env --placeholder "TODO"
```

### CI Pipeline

```bash
# Ensure all vars are documented
envdiff diff .env .env.example --strict
```

### Pre-deployment Check

```bash
# Compare local to production template
envdiff diff .env .env.production.example --format json | jq '.missing'
```

## Library Usage

```go
import "github.com/nikhileshva/envdiff/pkg/envfile"

// Parse
local, _ := envfile.Parse(".env")
example, _ := envfile.Parse(".env.example")

// Compare
diff := envfile.Diff(local, example)
fmt.Printf("Missing: %v\n", diff.Missing)

// Merge
merged := envfile.Merge(local, example, envfile.SourceWins)

// Write
envfile.Write(merged, ".env.merged")
```

## License

MIT
