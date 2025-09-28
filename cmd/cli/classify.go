package cli

import (
	"fmt"

	"github.com/samber/do"
	"github.com/spf13/cobra"
	"github.com/szehnder/imagehoarder/pkg/config"
	image_classifier "github.com/szehnder/imagehoarder/pkg/image-classifier"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
)

var classifyCmd = &cobra.Command{
	Use:   "classify [scan_pass_id]",
	Short: "Classify images in a scan pass using Ollama",
	Long:  `Classify all images in a scan pass using the configured Ollama model. If no scan pass ID is provided, the most recent scan pass will be used.`,
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// Setup dependencies
		injector, err := config.SetupDependencies(false)
		if err != nil {
			panic(err)
		}

		// Get scan pass ID
		var scanID uint
		if len(args) > 0 {
			scanPassID := args[0]
			fmt.Printf("Classifying images for scan pass: %s\n", scanPassID)

			// Parse scan pass ID
			if _, err := fmt.Sscanf(scanPassID, "%d", &scanID); err != nil {
				fmt.Printf("Invalid scan pass ID: %s\n", scanPassID)
				return
			}
		} else {
			// Get the most recent scan pass
			scanPassDAO := do.MustInvoke[interfaces.ScanPassDAO](injector)
			mostRecentScanPass, err := scanPassDAO.FindMostRecent()
			if err != nil {
				fmt.Printf("Failed to find most recent scan pass: %v\n", err)
				return
			}
			scanID = mostRecentScanPass.ID
			fmt.Printf("Classifying images for most recent scan pass: %d\n", scanID)
		}

		// Create classifier
		classifier, err := image_classifier.NewImageClassifier(injector)
		if err != nil {
			fmt.Printf("Failed to create classifier: %v\n", err)
			return
		}

		// Run classification
		fmt.Println("Starting classification...")
		if err := classifier.ClassifyScanImages(scanID); err != nil {
			fmt.Printf("Classification failed: %v\n", err)
			return
		}

		fmt.Println("Classification completed successfully!")
	},
}

func init() {
	rootCmd.AddCommand(classifyCmd)
}
