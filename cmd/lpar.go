package cmd

import (
	"encoding/json"
	"fmt"
	"github.com/ALutz273/hmc-cli/client"
	"github.com/spf13/cobra"
	"os"
	"text/tabwriter"
)

type LogicalPartition struct {
	UUID                           string  `json:"UUID"`
	PartitionID                    int     `json:"PartitionID"`
	PartitionName                  string  `json:"PartitionName"`
	PartitionType                  string  `json:"PartitionType"`
	PartitionState                 string  `json:"PartitionState"`
	RMCState                       string  `json:"RMCState"`
	OperatingSystemVersion         string  `json:"OperatingSystemVersion"`
	OperatingSystemType            string  `json:"OperatingSystemType"`
	Description                    *string `json:"Description"`
	MemoryMode                     string  `json:"MemoryMode"`
	MigrationState                 string  `json:"MigrationState"`
	PowerManagementMode            *string `json:"PowerManagementMode"`
	IsVirtualServiceAttentionLEDOn string  `json:"IsVirtualServiceAttentionLEDOn"`
	AllocatedVirtualProcessors     int     `json:"AllocatedVirtualProcessors"`
	ResourceMonitoringIPAddress    string  `json:"ResourceMonitoringIPAddress"`
	HasPhysicalIO                  string  `json:"HasPhysicalIO"`
	SystemName                     string  `json:"SystemName"`
	SharingMode                    string  `json:"SharingMode"`
	MigrationDisable               bool    `json:"MigrationDisable"`
	CurrentProcessors              int     `json:"CurrentProcessors"`
	LastActivatedProfile           string  `json:"LastActivatedProfile"`
	CurrentUncappedWeight          int     `json:"CurrentUncappedWeight"`
	RemoteRestartState             string  `json:"RemoteRestartState"`
	HasDedicatedProcessors         string  `json:"HasDedicatedProcessors"`
	AssociatedManagedSystem        string  `json:"AssociatedManagedSystem"`
	ReferenceCode                  string  `json:"ReferenceCode"`
	CurrentProcessingUnits         float64 `json:"CurrentProcessingUnits"`
	CurrentMemory                  float64 `json:"CurrentMemory"`
	ProgressState                  *string `json:"ProgressState"`
}

var showAllFields bool

var lparCmd = &cobra.Command{
	Use:   "lpar",
	Short: "List all LPARs",
	Long:  `Lists all Logical Partitions via HMC REST API (Quick Properties)`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Multi-HMC path
		if hmcFile != "" {
			entries, err := loadHMCFile(hmcFile)
			if err != nil {
				return fmt.Errorf("error: %w", err)
			}
			return runForEachHMC(entries, func(c *client.Client, host string) error {
				return lparList(c)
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

		return lparList(c)
	},
}

func init() {
	rootCmd.AddCommand(lparCmd)
	lparCmd.Flags().BoolVarP(&showAllFields, "all", "a", false, "Show all fields in JSON format")
}

// lparList fetches and prints LPARs using the provided authenticated client.
func lparList(c *client.Client) error {
	var lpars []LogicalPartition
	if err := c.GetJSON("/uom/LogicalPartition/quick/All", &lpars); err != nil {
		return fmt.Errorf("failed to get LPARs: %w", err)
	}

	if showAllFields {
		jsonData, err := json.MarshalIndent(lpars, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal JSON: %w", err)
		}
		fmt.Println(string(jsonData))
	} else {
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "UUID\tID\tName\tType\tState\tRMC\tIP\tOS")
		for _, lpar := range lpars {
			fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\t%s\t%s\t%s\n",
				lpar.UUID,
				lpar.PartitionID,
				lpar.PartitionName,
				lpar.PartitionType,
				lpar.PartitionState,
				lpar.RMCState,
				lpar.ResourceMonitoringIPAddress,
				lpar.OperatingSystemVersion)
		}
		w.Flush()
	}
	return nil
}
