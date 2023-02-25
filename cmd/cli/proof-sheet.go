package cli

import (
	"github.com/spf13/cobra"
	proof_sheet "github.com/szehnder/imagehoarder/pkg/proof-sheet"
)

var proofCmd = &cobra.Command{
	Use:   "proof",
	Short: "Takes all the potential matches in a Scan Pass and create a proof sheet",
	Long:  "Takes all the potential matches in a Scan Pass and create a proof sheet",
	Run: func(cmd *cobra.Command, args []string) {
		CheckError(proof_sheet.Run(args...))
	},
}

func init() {
	rootCmd.AddCommand(proofCmd)
}
