// Package diff provides comparison logic for env files.
package diff

import (
	"fmt"

	"github.com/nikhileshva/envdiff/pkg/envfile"
)

// Compare parses two env files and returns their differences.
func Compare(sourcePath, targetPath string) (*envfile.DiffResult, error) {
	source, err := envfile.Parse(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("parsing source %s: %w", sourcePath, err)
	}

	target, err := envfile.Parse(targetPath)
	if err != nil {
		return nil, fmt.Errorf("parsing target %s: %w", targetPath, err)
	}

	return envfile.Diff(source, target), nil
}
