package image_handler

import (
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"os"
	"strings"
)

func LoadImage(path string) (image.Image, error) {
	imgFile, err := os.Open(path)
	defer func() {
		_ = imgFile.Close()
	}()
	if err != nil {
		//log.Println("Cannot read file:", path, err)
		return nil, err
	}

	img, _, err := image.Decode(imgFile)
	if err != nil {
		//log.Println("Cannot decode file:", path, err)
		return nil, err
	}
	return img, nil
}

func IsImageFile(fi fs.FileInfo) bool {
	types := []string{".png", ".jpg", ".jpeg", ".heic", ".tiff"}
	if fi.Mode().IsRegular() {
		for _, t := range types {
			if strings.HasSuffix(fi.Name(), t) == true {
				return true
			}
		}
	}
	return false
}
