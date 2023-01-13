package finder

import (
	"ImageHoarder/pkg/config"
	"ImageHoarder/pkg/models"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"time"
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
	var (
		fileCounter int64
		imgCounter  int64
	)
	err = filepath.Walk(folder, func(path string, fi fs.FileInfo, err error) error {
		if isImageFile(fi) {
			fmt.Printf("Image: %s\n", path)
			fmt.Println("- size: ", fi.Size())
			fmt.Println("- name: ", fi.Name())
			fmt.Println(" - modified:", fi.ModTime())
			fmt.Println(" - extension: ", filepath.Ext(path))
			imgFile := models.ImageFile{
				FileName:   fi.Name(),
				FileSize:   fi.Size(),
				FilePath:   path,
				Extension:  filepath.Ext(path),
				ModifiedAt: fi.ModTime(),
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
	if err = db.Model(&models.ScanPass{}).Create(&scan).Error; err != nil {
		return err
	}
	return nil
}

//func visit(path string, fi fs.FileInfo, err error) error {
//	if isImageFile(fi) {
//		fmt.Printf("Image: %s\n", path)
//		fmt.Println("- size: ", fi.Size())
//		fmt.Println("- name: ", fi.Name())
//		fmt.Println(" - modified:", fi.ModTime())
//		fmt.Println(" - extension: ", filepath.Ext(path))
//		imgFile := models.ImageFile{
//			FileName:   fi.Name(),
//			FileSize:   fi.Size(),
//			FilePath:   path,
//			Extension:  filepath.Ext(path),
//			ModifiedAt: fi.ModTime(),
//		}
//	}
//	return nil
//}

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
