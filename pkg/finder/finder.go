package finder

import (
	"ImageHoarder/pkg/config"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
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

	return filepath.Walk(folder, visit)
}

func visit(path string, fi fs.FileInfo, err error) error {
	if isImageFile(fi) {
		fmt.Printf("Image: %s\n", path)
		fmt.Println("- size: ", fi.Size())
		fmt.Println("- name: ", fi.Name())
		fmt.Println(" - modified:", fi.ModTime())
	}
	return nil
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
