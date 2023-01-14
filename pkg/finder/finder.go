package finder

import (
	"ImageHoarder/pkg/config"
	"ImageHoarder/pkg/models"
	"fmt"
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
		if isImageFile(fi) {
			//fmt.Printf("Image: %s\n", path)
			//fmt.Println("- size: ", fi.Size())
			//fmt.Println("- name: ", fi.Name())
			//fmt.Println(" - modified:", fi.ModTime())
			//fmt.Println(" - extension: ", filepath.Ext(path))
			imgFile := models.ImageFile{
				FileName:   fi.Name(),
				FileSize:   fi.Size(),
				FilePath:   path,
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
	query = db.Model(&models.ImageFile{}).Find(&images).Where("scan_pass_id=?", scan.ID)
	if query.Error != nil {
		return err
	}
	var wg sync.WaitGroup

	hashToPersist := make(chan models.ImageFile)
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
			hashToPersist <- imgFile
		}(img, &wg)
	}
	go saveHashToDB(hashToPersist)
	wg.Wait()
	close(hashToPersist) // this should allow the
	fmt.Println("Should be done now")
	return nil
}

func saveHashToDB(imgs <-chan models.ImageFile) error {
	conf, err := config.LoadConfig()
	if err != nil {
		return err
	}
	db, err := config.SetupDB(conf)
	if err != nil {
		return err
	}
	for elem := range imgs {
		if err := db.Save(&elem).Error; err != nil {
			return err
		}
	}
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
	defer imgFile.Close()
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
