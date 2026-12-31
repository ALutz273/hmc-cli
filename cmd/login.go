package cmd

import (
	"fmt"
	"github.com/ALutz273/hmc-cli/client"
	"github.com/spf13/cobra"
	"os"
)

var (
	username string
	password string
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Login to HMC and get session token",
	Long:  `Authenticates with the HMC REST API and returns an X-API-Session token`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Multi-HMC path
		if hmcFile != "" {
			missing := []string{}
			if username == "" {
				missing = append(missing, "HMC_USER (-u)")
			}
			if password == "" {
				missing = append(missing, "PASS (-p)")
			}
			if len(missing) > 0 {
				return fmt.Errorf("error: missing required variables: %v", missing)
			}
			entries, err := loadHMCFile(hmcFile)
			if err != nil {
				return fmt.Errorf("error: %w", err)
			}
			return runForEachHMC(entries, func(c *client.Client, host string) error {
				fmt.Println(c.Token)
				return nil
			})
		}

		// Validate required parameters
		missing := []string{}
		if hmc == "" {
			missing = append(missing, "HMC (-H)")
		}
		if username == "" {
			missing = append(missing, "HMC_USER (-u)")
		}
		if password == "" {
			missing = append(missing, "PASS (-p)")
		}

		if len(missing) > 0 {
			return fmt.Errorf("error: missing required variables: %v", missing)
		}

		// Create client and login
		c := client.NewClient(hmc)
		tok, err := c.Login(username, password)
		if err != nil {
			return fmt.Errorf("error: no token received: %w", err)
		}

		// Output token (matching bash script behavior)
		fmt.Println(tok)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(loginCmd)

	loginCmd.Flags().StringVarP(&username, "user", "u", os.Getenv("HMC_USER"), "HMC username (can use HMC_USER env var)")
	loginCmd.Flags().StringVarP(&password, "password", "p", os.Getenv("PASS"), "HMC password (can use PASS env var)")
}
