package cli

import (
	"github.com/spf13/cobra"
	"github.com/szehnder/imagehoarder/pkg/compare"
)

var compareCmd = &cobra.Command{
	Use:   "compare",
	Short: "Takes all the images in a Scan Pass and compares them to each other",
	Long:  "Takes all the images in a Scan Pass and compares them to each other",
	Run: func(cmd *cobra.Command, args []string) {
		CheckError(compare.Run(args...))
	},
}

func init() {
	rootCmd.AddCommand(compareCmd)
}
