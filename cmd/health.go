package cmd

import (
	"fmt"

	"github.com/shashidhar-kittur/shapi-api-health-check/health"
	"github.com/spf13/cobra"
)

// healthCmd represents the health command
var healthCmd = &cobra.Command{
	Use:   "health [url]",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("checking health...")
		url := args[0]
		status, code, severity, err := health.Httpstatus(url)
		if err != nil {
			fmt.Printf("An Error Occured: %v", err)
		}
		fmt.Println("HTTP Status", status)
		fmt.Println("Status:", status)
		fmt.Println("Code:", code)
		fmt.Println("Severity:", severity)
		
	},
}

func init() {
	rootCmd.AddCommand(healthCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// healthCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// healthCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
