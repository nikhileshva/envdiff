// Package merge provides merge logic for env files.
package merge

import (
	"fmt"

	"github.com/nikhileshva/envdiff/pkg/envfile"
)

// MergeFiles parses two env files and merges them using the specified strategy.
func MergeFiles(sourcePath, targetPath string, strategy envfile.MergeStrategy) (*envfile.EnvFile, error) {
	source, err := envfile.Parse(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("parsing source %s: %w", sourcePath, err)
	}

	target, err := envfile.Parse(targetPath)
	if err != nil {
		return nil, fmt.Errorf("parsing target %s: %w", targetPath, err)
	}

	return envfile.Merge(source, target, strategy), nil
}
