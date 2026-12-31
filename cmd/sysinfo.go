package cmd

import (
	"fmt"
	"github.com/ALutz273/hmc-cli/client"
	"github.com/spf13/cobra"
	"os"
	"text/tabwriter"
)

type ManagedSystem struct {
	UUID           string `json:"UUID"`
	SystemName     string `json:"SystemName"`
	MTMS           string `json:"MTMS"`
	State          string `json:"State"`
	Firmware       string `json:"SystemFirmware"`
	SystemLocation string `json:"SystemLocation"`
}

var sysinfoCmd = &cobra.Command{
	Use:   "sysinfo",
	Short: "List all Managed Systems",
	Long:  `Lists all Managed Systems via HMC REST API (Quick Properties)`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Multi-HMC path
		if hmcFile != "" {
			entries, err := loadHMCFile(hmcFile)
			if err != nil {
				return fmt.Errorf("error: %w", err)
			}
			return runForEachHMC(entries, func(c *client.Client, host string) error {
				return sysinfoList(c)
			})
		}

		// Validate required parameters
		missing := []string{}
		if hmc == "" {
			missing = append(missing, "HMC (-H)")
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

		return sysinfoList(c)
	},
}

func init() {
	rootCmd.AddCommand(sysinfoCmd)
}

// sysinfoList fetches and prints managed systems using the provided authenticated client.
func sysinfoList(c *client.Client) error {
	var systems []ManagedSystem
	if err := c.GetJSON("/uom/ManagedSystem/quick/All", &systems); err != nil {
		return fmt.Errorf("failed to get managed systems: %w", err)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "UUID\tSystemName\tMTMS\tState\tFirmware\tLocation")
	for _, sys := range systems {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
			sys.UUID,
			sys.SystemName,
			sys.MTMS,
			sys.State,
			sys.Firmware,
			sys.SystemLocation)
	}
	w.Flush()
	return nil
}
