package cli

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/szehnder/imagehoarder/pkg/compare"
)

var compareCmd = &cobra.Command{
	Use:   "compare",
	Short: "Takes all the images in a Scan Pass and compares them to each other",
	Long:  "Takes all the images in a Scan Pass and compares them to each other",
	Run: func(cmd *cobra.Command, args []string) {
		viper.BindPFlag("distance_threshold", cmd.Flags().Lookup("distance-threshold"))
		interfaceArgs := make([]interface{}, len(args))
		for i, v := range args {
			interfaceArgs[i] = v
		}
		CheckError(compare.Run(interfaceArgs...))
	},
}

func init() {
	compareCmd.PersistentFlags().Int("distance-threshold", 1000, "Sets how far apart the hash can be to consider an item a 'match'")
	rootCmd.AddCommand(compareCmd)
}
