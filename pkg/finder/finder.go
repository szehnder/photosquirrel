package finder

import (
	"fmt"
	"github.com/rwcarlsen/goexif/exif"
	"github.com/rwcarlsen/goexif/tiff"
	"github.com/shopspring/decimal"
	"github.com/szehnder/imagehoarder/pkg/config"
	image_handler "github.com/szehnder/imagehoarder/pkg/image-handler"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/tasks"
	"github.com/szehnder/imagehoarder/pkg/workerpool"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
	"gorm.io/gorm"
	"log"

	"io/fs"
	"os"
	"path/filepath"
	"time"

	_ "golang.org/x/image/tiff"

	"github.com/corona10/goimagehash"
)

type ProcessImageResult struct {
	id  uint
	err error
}

func Run(folder string) error {
	conf, err := config.LoadConfig()
	if err != nil {
		return err
	}
	db, err := config.SetupDB(conf)
	if err != nil {
		return err
	}
	fmt.Println("Starting to scan folder: ", folder)

	p := mpb.New()

	scan := models.ScanPass{
		StartTime:         time.Now(),
		Target:            folder,
		SizeThreshold:     uint(conf.SizeThreshold),
		DistanceThreshold: uint(conf.DistanceThreshold),
		ConcurrentWorkers: uint(conf.ConcurrentWorkers),
	}
	query := db.Model(&scan).Create(&scan)
	if query.Error != nil {
		return err
	}

	var images []models.ImageFile
	images, fileCounter, err := findImageFiles(folder, scan.ID, conf)
	if err != nil {
		scan.ErrorMsg = err.Error()
	}
	fmt.Println("Files found: ", fileCounter)
	if len(images) == 0 {
		fmt.Println("No images found.")
		return nil
	}
	fmt.Println("Images found: ", len(images))
	fmt.Println("Saving images to database...")
	if err := db.CreateInBatches(&images, 100).Error; err != nil {
		return err
	}
	fmt.Println("Done saving found images to db. Starting to hash images with concurrency of ", conf.ConcurrentWorkers)
	scan.FilesFound = int64(fileCounter)
	scan.ImagesFound = int64(len(images))
	query = db.Save(&scan)
	if query.Error != nil {
		return query.Error
	}
	query = db.Where("scan_pass_id=?", scan.ID).Find(&images)
	if query.Error != nil {
		return err
	}

	waitC := make(chan bool)
	taskCount := len(images)
	resultC := make(chan ProcessImageResult, taskCount)

	wp := workerpool.NewBasicWorkerPool(conf.ConcurrentWorkers, func(image models.ImageFile) {
		ProcessImage(image, conf, db, resultC)
	})
	wp.Run()

	// This go routine listens for results from the worker pool
	go func() {
		enqueueBarName := "Enqueuing Images to Process"
		pb2 := p.New(int64(taskCount), mpb.BarStyle().Lbound("╢").Filler("▌").Tip("▌").Padding("░").Rbound("╟"),
			mpb.PrependDecorators(
				// display our name with one space on the right
				decor.Name(enqueueBarName, decor.WC{W: len(enqueueBarName) + 1, C: decor.DidentRight}),
				// replace ETA decorator with "done" message, OnComplete event
				decor.OnComplete(
					decor.AverageETA(decor.ET_STYLE_GO, decor.WC{W: 4}), "done",
				),
			),
			mpb.AppendDecorators(decor.Percentage()), mpb.BarFillerClearOnComplete(), mpb.BarPriority(0))

		for _, img := range images {
			wp.AddTask(img)
			pb2.Increment()
		}
	}()

	// This go routine listens for results from the worker pool
	go ProcessImagesOrchestrator(p, "Processing Images", taskCount, waitC, resultC)
	<-waitC
	//fmt.Printf("Finished hashing %v images\n", taskCount)
	go FindPotentialMatches(images, resultC, p, conf, db)
	go ProcessImagesOrchestrator(p, "Processing Dupes", taskCount, waitC, resultC)
	<-waitC

	var cnt int64
	if err := db.Model(&models.PotentialMatchDetails{}).Where("target_scan_pass_id=?", scan.ID).Count(&cnt).Error; err != nil {
		log.Fatalf("Error counting potential matches: %v", err)
	}
	scan.PotentialMatches = uint(cnt)
	scan.FinishedTime = time.Now()
	scan.Duration = scan.FinishedTime.Sub(scan.StartTime)
	if err := db.Save(&scan).Error; err != nil {
		log.Fatalf("Error saving scan pass: %v", err)
	}
	fmt.Println("Done.")
	return nil
}

func findImageFiles(folder string, scanPassID uint, conf config.AppConfig) ([]models.ImageFile, uint, error) {
	fileCounter := 0
	var images []models.ImageFile
	err := filepath.Walk(folder, func(path string, fi fs.FileInfo, err error) error {
		absPath, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		if fi != nil && image_handler.IsImageFile(fi) && fi.Size() >= int64(conf.SizeThreshold) {
			imgFile := models.ImageFile{
				FileName:   fi.Name(),
				FileSize:   fi.Size(),
				FilePath:   absPath,
				Extension:  filepath.Ext(path),
				ModifiedAt: fi.ModTime(),
				ScanPassID: scanPassID,
			}
			images = append(images, imgFile)
		}
		fileCounter++
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return images, uint(fileCounter), nil
}

func extractEXIFData(path string) ([]byte, error) {
	imageFile, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	x, err := exif.Decode(imageFile)
	if err != nil {
		return nil, err
	}
	return x.MarshalJSON()
}

type MyWalker struct {
	ExifData map[string]interface{}
}

func (w *MyWalker) Walk(name exif.FieldName, tag *tiff.Tag) error {
	w.ExifData[string(name)] = tag.String()
	return nil
}

func hashImage(path string) (*goimagehash.ImageHash, error) {
	img, err := image_handler.LoadImage(path)
	if err != nil {
		return nil, err
	}
	return goimagehash.AverageHash(img)
}

// This is the worker function that will be called by the worker pool
func ProcessImage(img models.ImageFile, conf config.AppConfig, db *gorm.DB, resultC chan ProcessImageResult) {
	hash, err := hashImage(img.FilePath)
	if err != nil {
		errMsg := err.Error()
		img.HashError = &errMsg
	} else {
		img.ImageHash = decimal.New(int64(hash.GetHash()), 0)
	}
	exifData, err := extractEXIFData(img.FilePath)
	img.ExifData = exifData
	if err != nil {
		errMsg := err.Error()
		img.ExifError = &errMsg
	}

	if err := db.Save(&img).Error; err != nil {
		resultC <- ProcessImageResult{img.ID, err}
	}

	resultC <- ProcessImageResult{img.ID, nil}
}

// This function listens for results from the worker pool
func ProcessImagesOrchestrator(p *mpb.Progress, title string, taskCount int, waitC chan bool, resultC chan ProcessImageResult) {
	var errorCount int
	// Listen for responses from the worker pool
	//progressbar.Default(int64(taskCount), "Hashing images")
	barName := title
	pb := p.New(int64(taskCount-1), mpb.BarStyle().Lbound("╢").Filler("▌").Tip("▌").Padding("░").Rbound("╟"),
		mpb.PrependDecorators(
			// display our name with one space on the right
			decor.Name(barName, decor.WC{W: len(barName) + 1, C: decor.DidentRight}),
			// replace ETA decorator with "done" message, OnComplete event
			decor.OnComplete(
				decor.AverageETA(decor.ET_STYLE_GO, decor.WC{W: 4}), "done",
			),
		),
		mpb.AppendDecorators(decor.Percentage()), mpb.BarFillerClearOnComplete(), mpb.BarPriority(1))

	for i := 0; i < taskCount; i++ {
		res := <-resultC
		if res.err != nil {
			errorCount++
			//log.Printf("[ImageHash] Task %d has been finished with error", res.id)
		} else {
			//log.Printf("[ImageHash] Task %d has been finished with result %d:", res.id, res.err)
		}

		if i == taskCount-1 {
			pb.SetCurrent(int64(taskCount))
			waitC <- true
		}
		pb.Increment()
	}
}

func FindPotentialMatches(images []models.ImageFile, resultC chan<- ProcessImageResult, p *mpb.Progress, conf config.AppConfig, db *gorm.DB) {
	taskCount := len(images)

	wp := workerpool.NewBasicWorkerPool(conf.ConcurrentWorkers, func(img models.ImageFile) {
		payload := tasks.ImageComparePayload{
			ImageFileId: img.ID,
			ScanPassId:  img.ScanPassID,
			ImageHash:   img.ImageHash,
			HashKind:    uint(img.HashKind),
		}
		proc := tasks.ImageComparator{
			Conf: conf,
			DB:   db,
		}
		err := proc.ImageComparisonHandler(payload)
		resultC <- ProcessImageResult{img.ID, err}

	})
	wp.Run()

	go func() {
		enqueueBarName := "Enqueuing Duplicate Checks"
		pb2 := p.New(int64(taskCount), mpb.BarStyle().Lbound("╢").Filler("▌").Tip("▌").Padding("░").Rbound("╟"),
			mpb.PrependDecorators(
				// display our name with one space on the right
				decor.Name(enqueueBarName, decor.WC{W: len(enqueueBarName) + 1, C: decor.DidentRight}),
				// replace ETA decorator with "done" message, OnComplete event
				decor.OnComplete(
					decor.AverageETA(decor.ET_STYLE_GO, decor.WC{W: 4}), "done",
				),
			),
			mpb.AppendDecorators(decor.Percentage()), mpb.BarFillerClearOnComplete(), mpb.BarPriority(0))
		for _, img := range images {
			wp.AddTask(img)
			pb2.Increment()
		}
	}()

}
