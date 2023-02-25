package proof_sheet

import (
	"bytes"
	_ "embed"
	"github.com/signintech/gopdf"
	"github.com/szehnder/imagehoarder/pkg/config"
	image_handler "github.com/szehnder/imagehoarder/pkg/image-handler"
	"github.com/szehnder/imagehoarder/pkg/models"
	"image/jpeg"
)

//go:embed ttf/Ubuntu-L.ttf
var font []byte

func Run(args ...string) error {
	pdf, err := DrawPDF(2)
	if err != nil {
		return err
	}
	pdf.SetCompressLevel(0)
	if err := pdf.WritePdf("proof-sheet.pdf"); err != nil {
		return err
	}
	return nil
}

func DrawPDF(scanPassID uint) (gopdf.GoPdf, error) {
	pdf := NewProofSheetPDF()
	if err := pdf.AddTTFFontData("loma", font); err != nil {
		return pdf, err
	}

	if err := pdf.SetFont("loma", "", 10); err != nil {
		return pdf, err
	}

	conf, err := config.LoadConfig()
	if err != nil {
		return pdf, err
	}
	db, err := config.SetupDB(conf)
	if err != nil {
		return pdf, err
	}

	distinctTargetIDsSQL := `
		SELECT DISTINCT target_id FROM potential_match_details
		WHERE target_scan_pass_id = ?
	`

	var targetIDs []uint
	if err := db.Raw(distinctTargetIDsSQL, scanPassID).Scan(&targetIDs).Error; err != nil {
		return pdf, err
	}

	const test1 = 10465

	var matches []models.PotentialMatchDetails
	if err := db.Model(&models.PotentialMatchDetails{}).Where("target_id = ?", test1).Scan(&matches).Error; err != nil {
		return pdf, err
	}

	pdf.AddPage()

	yOffset := pdf.MarginTop()
	const rowH = 120
	const textH = 12
	// TODO: fetch list of targets, first
	// TODO: for each target, fetch list of matches
	// For each target, draw a grid of matches

	for i, match := range matches {
		if i == 0 { // draw the target
			pdf.SetX(pdf.MarginLeft())
			pdf.SetY(yOffset)
			pdf.Cell(nil, "Target")
			pdf.Br(12)
			pdf.Cell(nil, match.TargetFilepath)
			yOffset += 32
			imgB, err := GetImageBytes(match.TargetFilepath)
			if err != nil {
				return pdf, err
			}
			imgH1, err := gopdf.ImageHolderByBytes(imgB)
			if err != nil {
				return pdf, err
			}
			pdf.ImageByHolder(imgH1, pdf.MarginLeft(), yOffset, &gopdf.Rect{W: rowH - 16, H: rowH - 16})
			yOffset += rowH
		}
		pdf.SetX(pdf.MarginLeft())
		pdf.SetY(yOffset)
		pdf.Cell(nil, match.MatchFilepath)
		yOffset += textH
		pdf.SetY(yOffset)

		imgB, err := GetImageBytes(match.MatchFilepath)
		if err != nil {
			return pdf, err
		}
		imgH1, err := gopdf.ImageHolderByBytes(imgB)
		if err != nil {
			return pdf, err
		}
		pdf.ImageByHolder(imgH1, pdf.MarginLeft(), yOffset, &gopdf.Rect{W: rowH - 16, H: rowH - 16})
		yOffset += rowH
	}
	pdf.SetX(pdf.MarginLeft())
	pdf.SetY(yOffset)
	pdf.Cell(nil, "final text")

	return pdf, nil
}

func GetImageBytes(path string) ([]byte, error) {
	img, err := image_handler.LoadImage(path)
	if err != nil {
		return nil, err
	}
	buf := new(bytes.Buffer)
	err = jpeg.Encode(buf, img, nil)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func NewProofSheetPDF() gopdf.GoPdf {
	pdf := gopdf.GoPdf{}

	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4}) //595.28, 841.89 = A4

	return pdf
}
