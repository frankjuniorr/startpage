package links

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Seed fills a repository that was never written with the links of a JSON file.
// A list the user emptied stays empty: only revision zero is seeded.
func Seed(ctx context.Context, repo Repository, path string) error {
	if path == "" {
		return nil
	}
	current, err := repo.Get(ctx)
	if err != nil || current.Revision != 0 {
		return err
	}
	raw, err := os.ReadFile(path) // #nosec G304 -- path comes from the operator's configuration
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read seed: %w", err)
	}
	var list []Link
	if err := json.Unmarshal(raw, &list); err != nil {
		return fmt.Errorf("parse seed: %w", err)
	}
	if list, err = Normalize(list); err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	_, err = repo.Replace(ctx, 0, list)
	if errors.Is(err, ErrConflict) {
		return nil // another replica seeded first
	}
	return err
}
