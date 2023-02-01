package cli

import (
	"github.com/spf13/cobra"
	gen_ts "github.com/szehnder/imagehoarder/pkg/gen-ts"
)

var genTS = &cobra.Command{
	Use:   "gen-ts",
	Short: "Generates Typescript code from the models",
	Long:  `Generates Typescript code from the models`,
	Run: func(cmd *cobra.Command, args []string) {
		CheckError(gen_ts.Run())
	},
}

func init() {
	rootCmd.AddCommand(genTS)
}
