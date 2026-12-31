package cmd

import (
	"encoding/json"
	"fmt"
	"github.com/ALutz273/hmc-cli/client"
	"github.com/spf13/cobra"
	"os"
	"strings"
)

var (
	lparUUID     string
	profileUUID  string
	listNames    bool
	outputFormat string
)

type ProfileEntry struct {
	Content struct {
		LogicalPartitionProfile struct {
			ProfileName string `json:"ProfileName"`
			Atom        struct {
				AtomID string `json:"AtomID"`
			} `json:"Atom"`
		} `json:"LogicalPartitionProfile"`
	} `json:"content"`
}

type ProfileFeed struct {
	Feed struct {
		Entries []ProfileEntry `json:"entries"`
	} `json:"feed"`
}

var lparProfilesCmd = &cobra.Command{
	Use:   "lpar-profiles",
	Short: "Get LPAR profiles",
	Long:  `Retrieves all profiles or a specific profile of an LPAR via HMC REST API`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Multi-HMC path
		if hmcFile != "" {
			if lparUUID == "" {
				return fmt.Errorf("error: missing required variables: %v", []string{"LPARUUID (-l)"})
			}
			entries, err := loadHMCFile(hmcFile)
			if err != nil {
				return fmt.Errorf("error: %w", err)
			}
			return runForEachHMC(entries, func(c *client.Client, host string) error {
				return lparProfilesRun(c)
			})
		}

		// Validate required parameters
		missing := []string{}
		if hmc == "" {
			missing = append(missing, "HMC (-H)")
		}
		if lparUUID == "" {
			missing = append(missing, "LPARUUID (-l)")
		}

		if len(missing) > 0 {
			return fmt.Errorf("error: missing required variables: %v", missing)
		}

		// Check if token is available (from flag or env)
		if token == "" {
			return fmt.Errorf("error: TOKEN not set (use -t or set the TOKEN env var)")
		}

		// Create client
		c := client.NewClient(hmc)
		c.Token = token

		return lparProfilesRun(c)
	},
}

func init() {
	rootCmd.AddCommand(lparProfilesCmd)

	lparProfilesCmd.Flags().StringVarP(&lparUUID, "lpar", "l", os.Getenv("LPARUUID"), "UUID of the LPAR (can use LPARUUID env var)")

	// Use LPARPROFILE env var, defaults to empty string (retrieves all profiles)
	defaultProfile := os.Getenv("LPARPROFILE")
	lparProfilesCmd.Flags().StringVarP(&profileUUID, "profile", "p", defaultProfile, "Profile name or UUID (can use LPARPROFILE env var, empty retrieves all profiles)")

	lparProfilesCmd.Flags().BoolVarP(&listNames, "list-names", "n", false, "List only profile names and UUIDs")

	// New flag for output format
	lparProfilesCmd.Flags().StringVarP(&outputFormat, "output", "o", "default", "Output format: 'default' (pretty JSON) or 'json'")
}

// lparProfilesRun fetches and prints LPAR profiles using the provided authenticated client.
func lparProfilesRun(c *client.Client) error {
	if listNames {
		allProfilesPath := fmt.Sprintf("/uom/LogicalPartition/%s/LogicalPartitionProfile", lparUUID)
		allProfilesBody, err := c.Get(allProfilesPath, "application/json")
		if err != nil {
			return fmt.Errorf("failed to fetch profiles: %w", err)
		}

		var profileFeed ProfileFeed
		if err := json.Unmarshal(allProfilesBody, &profileFeed); err != nil {
			return fmt.Errorf("failed to parse profiles: %w", err)
		}

		fmt.Println("Available profiles:")
		for _, entry := range profileFeed.Feed.Entries {
			fmt.Printf("  - %s (UUID: %s)\n",
				entry.Content.LogicalPartitionProfile.ProfileName,
				entry.Content.LogicalPartitionProfile.Atom.AtomID)
		}
		return nil
	}

	// Resolve profile name to UUID if needed
	resolvedProfileUUID := profileUUID
	if profileUUID != "" && len(profileUUID) != 36 {
		allProfilesPath := fmt.Sprintf("/uom/LogicalPartition/%s/LogicalPartitionProfile", lparUUID)
		allProfilesBody, err := c.Get(allProfilesPath, "application/json")
		if err != nil {
			return fmt.Errorf("failed to fetch profiles for name resolution: %w", err)
		}

		var profileFeed ProfileFeed
		if err := json.Unmarshal(allProfilesBody, &profileFeed); err != nil {
			return fmt.Errorf("failed to parse profiles: %w", err)
		}

		found := false
		for _, entry := range profileFeed.Feed.Entries {
			if entry.Content.LogicalPartitionProfile.ProfileName == profileUUID {
				resolvedProfileUUID = entry.Content.LogicalPartitionProfile.Atom.AtomID
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("profile with name '%s' not found", profileUUID)
		}
	}

	path := fmt.Sprintf("/uom/LogicalPartition/%s/LogicalPartitionProfile", lparUUID)
	if resolvedProfileUUID != "" {
		path = fmt.Sprintf("%s/%s", path, resolvedProfileUUID)
	}

	body, err := c.Get(path, "application/json")
	if err != nil {
		return fmt.Errorf("failed to get LPAR profiles: %w", err)
	}

	switch strings.ToLower(outputFormat) {
	case "json":
		fmt.Println(string(body))
	case "table", "default", "":
		var prettyJSON interface{}
		if err := json.Unmarshal(body, &prettyJSON); err == nil {
			formatted, _ := json.MarshalIndent(prettyJSON, "", "  ")
			fmt.Println(string(formatted))
		} else {
			fmt.Println(string(body))
		}
	default:
		return fmt.Errorf("unsupported output format: %s (use 'json' or 'default')", outputFormat)
	}
	return nil
}
