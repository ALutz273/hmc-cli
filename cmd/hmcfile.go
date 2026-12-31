package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/ALutz273/hmc-cli/client"
)

// HMCEntry represents a single HMC target in a multi-HMC JSON file.
type HMCEntry struct {
	Host     string `json:"host"`
	User     string `json:"user"`
	Password string `json:"password"`
}

// loadHMCFile reads a JSON file and returns a slice of HMCEntry.
func loadHMCFile(path string) ([]HMCEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read HMC file: %w", err)
	}
	var entries []HMCEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("failed to parse HMC file: %w", err)
	}
	return entries, nil
}

// runForEachHMC iterates over HMC entries, logs in to each one, and calls fn
// with the authenticated client. Login failures print a warning to stderr and
// skip that entry; errors returned by fn are also printed and skipped. After
// all entries have been processed, an error is returned if any of them failed.
func runForEachHMC(entries []HMCEntry, fn func(c *client.Client, host string) error) error {
	failed := 0
	for _, entry := range entries {
		c := client.NewClient(entry.Host)
		if _, err := c.Login(entry.User, entry.Password); err != nil {
			fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", entry.Host, err)
			failed++
			continue
		}
		fmt.Printf("\n=== %s ===\n", entry.Host)
		if err := fn(c, entry.Host); err != nil {
			fmt.Fprintf(os.Stderr, "error on %s: %v\n", entry.Host, err)
			failed++
		}
	}
	if failed > 0 {
		return fmt.Errorf("error: %d of %d HMCs failed", failed, len(entries))
	}
	return nil
}
