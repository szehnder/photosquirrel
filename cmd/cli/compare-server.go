package cli

import (
	"ImageHoarder/pkg/compare"
	"github.com/spf13/cobra"
)

var compareServer = &cobra.Command{
	Use:   "compare-server",
	Short: "Processes items in image comparison async queue",
	Long:  "Processes items in image comparison async queue.",
	Run: func(cmd *cobra.Command, args []string) {
		CheckError(compare.StartServer())
	},
}

func init() {
	rootCmd.AddCommand(compareServer)
}
