package cli

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/finder"
)

var finderCmd = &cobra.Command{
	Use:   "find <folder_path>",
	Short: "Fetches the complete list of images in the target directory",
	Long:  `Fetches the complete list of images in the target directory (recursively).`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		target := args[0]
		viper.BindPFlag("distance_threshold", cmd.Flags().Lookup("distance-threshold"))
		viper.BindPFlag("size_threshold", cmd.Flags().Lookup("size-threshold"))
		viper.BindPFlag("concurrent_workers", cmd.Flags().Lookup("concurrent-workers"))

		// Set up dependencies
		injector, err := config.SetupDependencies(false)
		if err != nil {
			panic(err)
		}

		// Set the injector as the default for the finder
		config.SetDefaultInjector(injector)

		sizeThreshold := viper.GetInt("size_threshold")
		CheckError(finder.Run(target, &sizeThreshold))
	},
}

func init() {
	finderCmd.PersistentFlags().Int("distance-threshold", 1000, "Sets how far apart the hash can be to consider an item a 'match'")
	finderCmd.PersistentFlags().Int("size-threshold", 1000000, "Sets how far apart the size can be to consider an item a 'match'")
	finderCmd.PersistentFlags().Int("concurrent-workers", 50, "Sets how many concurrent workers to use")
	rootCmd.AddCommand(finderCmd)
}
