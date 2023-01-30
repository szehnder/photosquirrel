package finder

import (
	"fmt"
	"github.com/rwcarlsen/goexif/exif"
	"github.com/rwcarlsen/goexif/tiff"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "golang.org/x/image/tiff"

	"github.com/corona10/goimagehash"
)

func Run(folder string) error {
	conf, err := config.LoadConfig()
	if err != nil {
		return err
	}
	fmt.Println("conf: ", conf)
	db, err := config.SetupDB(conf)
	if err != nil {
		return err
	}
	fmt.Println("db: ", db)

	scan := models.ScanPass{
		StartTime: time.Now(),
		Target:    folder,
	}
	query := db.Model(&scan).Create(&scan)
	if query.Error != nil {
		return err
	}
	var (
		fileCounter int64
		imgCounter  int64
	)
	err = filepath.Walk(folder, func(path string, fi fs.FileInfo, err error) error {
		absPath, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		if fi != nil && isImageFile(fi) {
			//fmt.Printf("Image: %s\n", path)
			//fmt.Println("- size: ", fi.Size())
			//fmt.Println("- name: ", fi.Name())
			//fmt.Println(" - modified:", fi.ModTime())
			//fmt.Println(" - extension: ", filepath.Ext(path))
			imgFile := models.ImageFile{
				FileName:   fi.Name(),
				FileSize:   fi.Size(),
				FilePath:   absPath,
				Extension:  filepath.Ext(path),
				ModifiedAt: fi.ModTime(),
				ScanPassID: scan.ID,
			}
			imgCounter++
			if err := db.Model(&models.ImageFile{}).Create(&imgFile).Error; err != nil {
				return err
			}
		}
		fileCounter++
		return nil
	})
	if err != nil {
		scan.ErrorMsg = err.Error()
	}
	scan.FilesFound = fileCounter + imgCounter
	scan.ImagesFound = imgCounter
	query = db.Save(&scan)
	if query.Error != nil {
		return query.Error
	}
	var images []models.ImageFile
	query = db.Debug().Where("scan_pass_id=?", scan.ID).Find(&images)
	if query.Error != nil {
		return err
	}
	var wg sync.WaitGroup

	hashToPersist := make(chan models.ImageFile)
	doneSignal := make(chan int)

	go saveHashToDB(db, hashToPersist, doneSignal)
	for _, img := range images {
		wg.Add(1)
		go func(imgFile models.ImageFile, wg *sync.WaitGroup) {
			hash, err := hashImage(imgFile.FilePath)
			if err != nil {
				msg := err.Error()
				imgFile.DecodeError = &msg
			} else {
				imgFile.Hash = int64(hash.GetHash())
				imgFile.HashKind = int(hash.GetKind())
			}
			exifData, err := extractEXIFData(imgFile.FilePath)
			if err != nil {
				msg := err.Error()
				imgFile.ExifError = &msg
			} else {
				imgFile.ExifData = exifData
			}
			hashToPersist <- imgFile
			wg.Done()
		}(img, &wg)
	}
	wg.Wait()
	close(hashToPersist) // this should allow the
	hashesSaved := <-doneSignal
	fmt.Printf("Saved %v hashes to DB", hashesSaved)
	return nil
}

func saveHashToDB(db *gorm.DB, imgChan <-chan models.ImageFile, doneChan chan<- int) {
	fmt.Println("DB Worker - started...")
	rowsSaved := 0
	var batch []models.ImageFile
	const batchSize = 100
	for elem := range imgChan {
		batch = append(batch, elem)
		if len(batch) == batchSize {
			if err := db.Save(&batch).Error; err != nil {
				fmt.Println("Trouble saving a batch of image hashes - ", err)
			} else {
				rowsSaved += len(batch)
			}
			batch = []models.ImageFile{} // empty the array
		}
	}
	if err := db.Save(&batch).Error; err != nil {
		fmt.Println("Trouble saving last batch of image hashes - ", err)
	} else {
		rowsSaved += len(batch)
	}
	doneChan <- rowsSaved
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
	img, err := loadImage(path)
	if err != nil {
		return nil, err
	}
	return goimagehash.AverageHash(img)
}

func loadImage(path string) (image.Image, error) {
	imgFile, err := os.Open(path)
	defer func() {
		_ = imgFile.Close()
	}()
	if err != nil {
		log.Println("Cannot read file:", path, err)
		return nil, err
	}

	img, _, err := image.Decode(imgFile)
	if err != nil {
		log.Println("Cannot decode file:", path, err)
		return nil, err
	}
	return img, nil
}

func isImageFile(fi fs.FileInfo) bool {
	types := []string{".png", ".jpg", ".jpeg", ".heic", ".tiff"}
	if fi.Mode().IsRegular() {
		for _, t := range types {
			if strings.Contains(fi.Name(), t) == true {
				return true
			}
		}
	}
	return false
}
