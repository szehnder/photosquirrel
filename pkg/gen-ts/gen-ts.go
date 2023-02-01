package gen_ts

import (
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/tkrajina/typescriptify-golang-structs/typescriptify"
)

func Run() error {
	converter := typescriptify.New().
		Add(models.ImageFile{}).
		Add(models.PotentialMatch{}).
		Add(models.ScanPass{}).
		Add(models.PotentialMatchDetails{})
	return converter.ConvertToFile("generated-ts/imagehoarder-models.gen.ts")
}
