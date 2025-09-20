package finder

import (
	"fmt"
	"log"
	"strings"

	"github.com/rwcarlsen/goexif/exif"
	"github.com/rwcarlsen/goexif/tiff"
	"github.com/samber/do"
	"github.com/shopspring/decimal"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/hasher"
	image_handler "github.com/szehnder/imagehoarder/pkg/image-handler"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/tasks"
	"github.com/szehnder/imagehoarder/pkg/workerpool"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"
	"gorm.io/gorm"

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

func Run(folder string, sizeThreshold *int) error {
	injector := do.DefaultInjector
	conf := do.MustInvoke[config.AppConfig](injector)

	db := do.MustInvoke[*gorm.DB](injector)

	p := mpb.New()

	// Use custom size threshold if provided, otherwise use default from config
	scanSizeThreshold := conf.SizeThreshold
	if sizeThreshold != nil {
		scanSizeThreshold = *sizeThreshold
	}

	scan := models.ScanPass{
		StartTime:         time.Now(),
		Target:            folder,
		SizeThreshold:     uint(scanSizeThreshold),
		DistanceThreshold: uint(conf.DistanceThreshold),
		ConcurrentWorkers: uint(conf.ConcurrentWorkers),
	}
	fmt.Println("----------------[Configuration]--------------------")
	fmt.Println("Size threshold: ", scanSizeThreshold)
	fmt.Println("Distance threshold: ", conf.DistanceThreshold)
	fmt.Println("Concurrent workers: ", conf.ConcurrentWorkers)
	fmt.Println("---------------------------------------------------")
	fmt.Println("Looking for images in folder: ", folder)

	query := db.Model(&scan).Create(&scan)
	if query.Error != nil {
		return query.Error
	}

	var images []models.ImageFile
	images, fileCounter, err := findImageFiles(folder, scan.ID, conf, scanSizeThreshold)
	if err != nil {
		scan.ErrorMsg = err.Error()
	}
	fmt.Println("Files found: ", fileCounter)
	if len(images) == 0 {
		fmt.Println("No images found.")
		return nil
	}
	fmt.Println("Images found: ", len(images))
	fmt.Println("Enqueuing images to process...")
	if err := db.CreateInBatches(&images, 100).Error; err != nil {
		return err
	}
	fmt.Println("Done enqueuing images to process.")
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
	go ProcessImagesOrchestrator(p, "Processing Hashes and Exif Info", taskCount, waitC, resultC)
	go func() {
		for _, img := range images {
			wp.AddTask(img)
		}
	}()

	<-waitC
	wp.Stop()

	comparisonWp := workerpool.NewBasicWorkerPool(conf.ConcurrentWorkers, nil)
	go ProcessImagesOrchestrator(p, "Looking for Dupes", taskCount, waitC, resultC)
	go FindPotentialMatches(images, resultC, p, conf, db, comparisonWp)
	<-waitC
	comparisonWp.Stop()

	var cnt int64
	if err := db.Model(&models.PotentialMatchDetails{}).Where("target_scan_pass_id=?", scan.ID).Count(&cnt).Error; err != nil {
		return fmt.Errorf("Error counting potential matches: %w", err)
	}
	scan.PotentialMatches = uint(cnt)
	scan.FinishedTime = time.Now()
	scan.Duration = scan.FinishedTime.Sub(scan.StartTime).Nanoseconds()
	if err := db.Save(&scan).Error; err != nil {
		return fmt.Errorf("Error saving scan pass: %w", err)
	}
	fmt.Println("Done.  Found ", cnt, " potential duplicates.")
	return nil
}

func findImageFiles(folder string, scanPassID uint, conf config.AppConfig, sizeThreshold int) ([]models.ImageFile, uint, error) {
	fileCounter := 0
	var images []models.ImageFile
	err := filepath.Walk(folder, func(path string, fi fs.FileInfo, err error) error {
		// Skip "PhotoSquirrel-Duplicates" directories
		if fi != nil && fi.IsDir() && fi.Name() == "PhotoSquirrel-Duplicates" {
			return filepath.SkipDir
		}

		absPath, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		if fi != nil && image_handler.IsImageFile(fi) && fi.Size() >= int64(sizeThreshold) {
			imgFile := models.ImageFile{
				FileName:   fi.Name(),
				FileSize:   fi.Size(),
				FilePath:   absPath,
				Extension:  filepath.Ext(path),
				ModifiedAt: fi.ModTime().UTC().Round(time.Second),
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
	// Handle Docker container file access
	// If running in Docker, the host filesystem is mounted at /host
	// Check if we're in a container and need to adjust the path
	adjustedPath := path
	if _, err := os.Stat("/host"); err == nil {
		// We're in a container with host filesystem mounted
		// If the path doesn't already start with /host, prepend it
		if !strings.HasPrefix(path, "/host") {
			adjustedPath = "/host" + path
		}
	}

	imageFile, err := os.Open(adjustedPath)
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

func hashImage(conf config.AppConfig, path string, fileSize int64) (*goimagehash.ImageHash, error) {
	img, err := image_handler.LoadImage(path)
	if err != nil {
		return nil, err
	}

	// Use the new advanced hashing system
	hashManager := hasher.NewHashManager(conf)
	return hashManager.ComputeHash(img, path, fileSize)
}

// This is the worker function that will be called by the worker pool
func ProcessImage(img models.ImageFile, conf config.AppConfig, db *gorm.DB, resultC chan ProcessImageResult) {
	// Generate hash
	hash, err := hashImage(conf, img.FilePath, img.FileSize)
	if err != nil {
		errMsg := err.Error()
		img.HashError = &errMsg
	} else {
		img.ImageHash = decimal.New(int64(hash.GetHash()), 0)
	}

	// Extract EXIF data
	exifData, err := extractEXIFData(img.FilePath)
	img.ExifData = exifData
	if err != nil {
		errMsg := err.Error()
		img.ExifError = &errMsg
	}

	// Extract image dimensions
	width, height, err := extractImageDimensions(img.FilePath)
	if err != nil {
		errMsg := err.Error()
		img.DecodeError = &errMsg
	} else {
		img.Width = &width
		img.Height = &height

		// Calculate aspect ratio
		if width > 0 && height > 0 {
			aspectRatio := decimal.NewFromFloat(float64(width) / float64(height))
			img.AspectRatio = &aspectRatio
		}
	}

	if err := db.Save(&img).Error; err != nil {
		resultC <- ProcessImageResult{img.ID, err}
	}

	resultC <- ProcessImageResult{img.ID, nil}
}

// extractImageDimensions extracts width and height from an image file
func extractImageDimensions(path string) (int, int, error) {
	img, err := image_handler.LoadImage(path)
	if err != nil {
		return 0, 0, err
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	return width, height, nil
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
			decor.Name(barName, decor.WC{W: len(barName) + 1}),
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
		}

		if i == taskCount-1 {
			pb.SetCurrent(int64(taskCount))
			waitC <- true
		}
		pb.Increment()
	}
}

func FindPotentialMatches(images []models.ImageFile, resultC chan<- ProcessImageResult, p *mpb.Progress, conf config.AppConfig, db *gorm.DB, wp workerpool.WorkerPool) {
	proc := tasks.ImageComparator{
		Conf: conf,
		DB:   db,
	}
	wp.SetProcessorFunc(func(img models.ImageFile) {
		payload := tasks.ImageComparePayload{
			ImageFileId: img.ID,
			ScanPassId:  img.ScanPassID,
			ImageHash:   img.ImageHash,
			HashKind:    uint(img.HashKind),
		}
		err := proc.ImageComparisonHandler(payload)
		resultC <- ProcessImageResult{img.ID, err}

	})
	wp.Run()

	go func() {
		for _, img := range images {
			wp.AddTask(img)
		}
	}()

}
