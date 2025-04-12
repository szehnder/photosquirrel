package models

type GetScanImagesResponse struct {
	Images []ImageFile `json:"images"`
	Total  int64       `json:"total"`
}
