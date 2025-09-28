package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/szehnder/imagehoarder/pkg/config"
)

var updateStatusCmd = &cobra.Command{
	Use:   "update-status",
	Short: "Update status field for all image files",
	Long:  `Update the status field to 'active' for all image files that have null or empty status`,
	Run: func(cmd *cobra.Command, args []string) {
		// Setup dependencies
		injector, err := config.SetupDependencies(false)
		if err != nil {
			panic(err)
		}

		// Setup database
		db, err := config.SetupDB(injector)
		if err != nil {
			fmt.Printf("Failed to setup database: %v\n", err)
			return
		}

		// Update all image_files to have status 'active' if it's null or empty
		result := db.Exec("UPDATE image_files SET status = 'active' WHERE status IS NULL OR status = ''")
		if result.Error != nil {
			fmt.Printf("Failed to update status: %v\n", result.Error)
			return
		}

		fmt.Printf("Updated %d rows\n", result.RowsAffected)

		// Check current status values
		var count int64
		db.Model(&struct{}{}).Table("image_files").Count(&count)
		fmt.Printf("Total image_files: %d\n", count)

		var activeCount int64
		db.Model(&struct{}{}).Table("image_files").Where("status = 'active'").Count(&activeCount)
		fmt.Printf("Active image_files: %d\n", activeCount)

		var resolvedCount int64
		db.Model(&struct{}{}).Table("image_files").Where("status = 'resolved'").Count(&resolvedCount)
		fmt.Printf("Resolved image_files: %d\n", resolvedCount)
	},
}

func init() {
	rootCmd.AddCommand(updateStatusCmd)
}
