package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/ALutz273/hmc-cli/client"
	"github.com/spf13/cobra"
)

type VirtualIOServer struct {
	UUID                           string  `json:"UUID"`
	PartitionID                    int     `json:"PartitionID"`
	PartitionName                  string  `json:"PartitionName"`
	PartitionType                  string  `json:"PartitionType"`
	PartitionState                 string  `json:"PartitionState"`
	RMCState                       string  `json:"RMCState"`
	OperatingSystemVersion         string  `json:"OperatingSystemVersion"`
	Description                    *string `json:"Description"`
	MemoryMode                     string  `json:"MemoryMode"`
	AllocatedVirtualProcessors     int     `json:"AllocatedVirtualProcessors"`
	ResourceMonitoringIPAddress    string  `json:"ResourceMonitoringIPAddress"`
	HasPhysicalIO                  string  `json:"HasPhysicalIO"`
	SystemName                     string  `json:"SystemName"`
	CurrentProcessors              int     `json:"CurrentProcessors"`
	CurrentProcessingUnits         float64 `json:"CurrentProcessingUnits"`
	CurrentMemory                  float64 `json:"CurrentMemory"`
	AssociatedManagedSystem        string  `json:"AssociatedManagedSystem"`
	ReferenceCode                  string  `json:"ReferenceCode"`
	IsVirtualServiceAttentionLEDOn string  `json:"IsVirtualServiceAttentionLEDOn"`
	// VIO-specific fields
	VirtualSCSIAdapters              []interface{} `json:"VirtualSCSIAdapters,omitempty"`
	VirtualFibreChannelAdapters      []interface{} `json:"VirtualFibreChannelAdapters,omitempty"`
	VirtualEthernetAdapters          []interface{} `json:"VirtualEthernetAdapters,omitempty"`
	SharedEthernetAdapters           []interface{} `json:"SharedEthernetAdapters,omitempty"`
	TrunkAdapters                    []interface{} `json:"TrunkAdapters,omitempty"`
	PhysicalFibreChannelAdapters     []interface{} `json:"PhysicalFibreChannelAdapters,omitempty"`
	PhysicalVolumes                  []interface{} `json:"PhysicalVolumes,omitempty"`
	MediaRepositories                []interface{} `json:"MediaRepositories,omitempty"`
	FreeIOAdaptersForLinkAggregation int           `json:"FreeIOAdaptersForLinkAggregation,omitempty"`
}

var (
	showAllVIOFields bool
	verboseVIO       bool
)

var vioCmd = &cobra.Command{
	Use:   "vio",
	Short: "List all Virtual I/O Servers",
	Long:  `Lists all Virtual I/O Servers (VIOS) via HMC REST API with detailed facts`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Multi-HMC path
		if hmcFile != "" {
			entries, err := loadHMCFile(hmcFile)
			if err != nil {
				return fmt.Errorf("error: %w", err)
			}
			return runForEachHMC(entries, func(c *client.Client, host string) error {
				return vioList(c)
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

		return vioList(c)
	},
}

func init() {
	rootCmd.AddCommand(vioCmd)
	vioCmd.Flags().BoolVarP(&showAllVIOFields, "all", "a", false, "Show all fields in JSON format (optional)")
	vioCmd.Flags().BoolVarP(&verboseVIO, "verbose", "v", false, "Show extended information including UUID and System name")
}

// vioList fetches and prints VIO servers using the provided authenticated client.
func vioList(c *client.Client) error {
	var vios []VirtualIOServer
	if err := c.GetJSON("/uom/VirtualIOServer/quick/All", &vios); err != nil {
		return fmt.Errorf("failed to get VIO servers: %w", err)
	}

	if showAllVIOFields {
		jsonData, err := json.MarshalIndent(vios, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal JSON: %w", err)
		}
		fmt.Println(string(jsonData))
	} else if verboseVIO {
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "UUID\tID\tName\tState\tRMC\tIP Address\tOS Version\tCPU\tMemory(GB)\tSystem")
		for _, vio := range vios {
			fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\t%s\t%s\t%d\t%.2f\t%s\n",
				vio.UUID,
				vio.PartitionID,
				vio.PartitionName,
				vio.PartitionState,
				vio.RMCState,
				vio.ResourceMonitoringIPAddress,
				vio.OperatingSystemVersion,
				vio.CurrentProcessors,
				vio.CurrentMemory/1024.0,
				vio.SystemName)
		}
		w.Flush()
	} else {
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tName\tState\tRMC\tOS Version\tCPU\tMemory(GB)")
		for _, vio := range vios {
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%d\t%.1f\n",
				vio.PartitionID,
				vio.PartitionName,
				vio.PartitionState,
				vio.RMCState,
				vio.OperatingSystemVersion,
				vio.CurrentProcessors,
				vio.CurrentMemory/1024.0)
		}
		w.Flush()
	}
	return nil
}
