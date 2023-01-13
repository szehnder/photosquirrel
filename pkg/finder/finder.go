package finder

import (
	"ImageHoarder/pkg/config"
	"fmt"
	"io/fs"
	"path/filepath"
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
		fmt.Printf("Visited: %s\n - size: %v\n", path, fi.Size())
	}
	return nil
}

func isImageFile(fi fs.FileInfo) bool {
	return fi.Mode().IsRegular() && (fi.Name() == ".jpg" || fi.Name() == ".png")
}
