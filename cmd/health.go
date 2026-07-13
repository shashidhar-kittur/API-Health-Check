package cmd

import (
	"fmt"

	"github.com/shashidhar-kittur/shapi-api-health-check/health"
	"github.com/spf13/cobra"
)

// healthCmd represents the health command
var healthCmd = &cobra.Command{
	Use:   "health [url]",
	Short: "Check the health status of a service",
	Long: `Health is a CLI tool to perform health checks on various services.

It currently supports HTTP status checking and displays results in a table format.
You can use it to monitor if your application or API is running properly.

Examples:
  # Check a single URL
  shapi health https://api.example.com`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("checking health...")
		url := args[0]
		err := health.Httpstatus(url)
		if err != nil {
			fmt.Printf("An Error Occured: %v", err)
		}

	},
}

func init() {
	rootCmd.AddCommand(healthCmd)

}
