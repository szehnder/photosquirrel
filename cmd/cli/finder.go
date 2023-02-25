package cli

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/szehnder/imagehoarder/pkg/finder"
)

var finderCmd = &cobra.Command{
	Use:   "find",
	Short: "Fetches the complete list of images in the target directory",
	Long:  `Fetches the complete list of images in the target directory (recursively).`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		target := args[0]
		viper.BindPFlag("distance_threshold", cmd.Flags().Lookup("distance-threshold"))
		fmt.Println("target: ", target)
		CheckError(finder.Run(target))
	},
}

func init() {
	finderCmd.PersistentFlags().Int("distance-threshold", 1000, "Sets how far apart the hash can be to consider an item a 'match'")
	rootCmd.AddCommand(finderCmd)
}
