package gen_ts

import (
	"time"

	"github.com/shopspring/decimal"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/tkrajina/typescriptify-golang-structs/typescriptify"
)

func Run() error {
	converter := typescriptify.New()

	// Add custom type mappings
	converter.Add(time.Time{})
	converter.Add(decimal.Decimal{})
	converter.ManageType(time.Time{}, typescriptify.TypeOptions{TSType: "number"})
	converter.ManageType(decimal.Decimal{}, typescriptify.TypeOptions{TSType: "string"})

	// Add models
	converter.Add(models.ImageFile{}).
		Add(models.PotentialMatch{}).
		Add(models.ScanPass{}).
		Add(models.PotentialMatchDetails{}).
		Add(models.GetScanImagesResponse{}).
		Add(models.AppSettings{}).
		Add(models.ClassificationConfig{}).
		Add(models.FolderScanHistory{}).
		Add(models.FileChangeReport{}).
		Add(models.FileInfo{}).
		Add(models.ChangeSummary{}).
		Add(models.ScanOptions{}).
		Add(models.ScanPreview{})

	return converter.ConvertToFile("generated-ts/imagehoarder-models.gen.ts")
}
