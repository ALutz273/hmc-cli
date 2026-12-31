package cmd

import (
	"fmt"
	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
	"os"
)

// version is the CLI version. It defaults to "dev" and is overwritten by
// SetVersion() from main, which receives the value injected via -ldflags.
var version = "dev"

// SetVersion sets the version string reported by --version.
func SetVersion(v string) {
	if v != "" {
		version = v
	}
}

var (
	hmc         string
	token       string
	hmcFile     string
	showVersion bool
	debug       bool
)

var rootCmd = &cobra.Command{
	Use:   "hmc-cli",
	Short: "HMC REST API CLI Tool",
	Long:  `A command-line tool for interacting with IBM PowerVM HMC REST API`,
	// main prints errors once; do not let Cobra print them again with the usage text
	SilenceErrors: true,
	SilenceUsage:  true,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if debug {
			zerolog.SetGlobalLevel(zerolog.DebugLevel)
		} else {
			zerolog.SetGlobalLevel(zerolog.ErrorLevel)
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		if showVersion {
			fmt.Printf("hmc-cli version %s\n", version)
			return
		}
		cmd.Help()
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&hmc, "hmc", "H", os.Getenv("HMC"), "HMC hostname/IP (can use HMC env var)")
	rootCmd.PersistentFlags().StringVarP(&token, "token", "t", os.Getenv("TOKEN"), "X-API-Session token (can use TOKEN env var)")
	rootCmd.PersistentFlags().StringVarP(&hmcFile, "hmc-file", "f", os.Getenv("HMC_FILE"), "JSON file with multiple HMC targets (can use HMC_FILE env var)")
	rootCmd.Flags().BoolVarP(&showVersion, "version", "v", false, "Show version information")
	rootCmd.PersistentFlags().BoolVarP(&debug, "debug", "d", false, "Enable debug logging")
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}
