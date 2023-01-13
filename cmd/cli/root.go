package cli

import (
	"fmt"
	"github.com/spf13/cobra"
	"log"
	"os"
)

type JobResult struct {
	Output string
}

var rootCmd = &cobra.Command{
	Use:   "github",
	Short: "github - a simple CLI pull details down from github to a DB",
	Long:  `github - a simple CLI to pull details down from Github for analysis`,
	Run: func(cmd *cobra.Command, args []string) {
		//inspectCmd.Flags().BoolVarP(&onlyDigits, "digits", "d", false, "Count only digits")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Whoops. There was an error while executing your CLI '%s'", err)
		os.Exit(1)
	}
}

func CheckError(err error) {
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}
