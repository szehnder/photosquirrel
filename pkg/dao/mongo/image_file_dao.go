package mongo

import (
	"context"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ImageFileDAO struct {
	collection *mongo.Collection
}

func NewImageFileDAO(injector *do.Injector) (*ImageFileDAO, error) {
	db := do.MustInvoke[*mongo.Database](injector)
	return &ImageFileDAO{collection: db.Collection("image_files")}, nil
}

func (d *ImageFileDAO) Find(id uint) (models.ImageFile, error) {
	var image models.ImageFile
	err := d.collection.FindOne(context.Background(), bson.M{"_id": id}).Decode(&image)
	return image, err
}

func (d *ImageFileDAO) FindByScanPassId(scanPassID uint, page int, pageSize int, sortBy string, sortOrder string) ([]models.ImageFile, int64, error) {
	// Validate sort parameters
	validSortFields := map[string]bool{
		"file_name":   true,
		"file_size":   true,
		"created_at":  true,
		"modified_at": true,
	}

	if !validSortFields[sortBy] {
		sortBy = "created_at" // Default sort field
	}

	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc" // Default sort order
	}

	// Calculate skip
	skip := int64((page - 1) * pageSize)

	// Get total count
	total, err := d.collection.CountDocuments(context.Background(), bson.M{"scan_pass_id": scanPassID})
	if err != nil {
		return nil, 0, err
	}

	// Create sort options
	sortOrderInt := 1
	if sortOrder == "desc" {
		sortOrderInt = -1
	}
	sortOptions := options.Find().SetSort(bson.D{{Key: sortBy, Value: sortOrderInt}}).
		SetSkip(skip).
		SetLimit(int64(pageSize))

	// Get paginated results
	cursor, err := d.collection.Find(context.Background(), bson.M{"scan_pass_id": scanPassID}, sortOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(context.Background())

	var images []models.ImageFile
	if err = cursor.All(context.Background(), &images); err != nil {
		return nil, 0, err
	}

	return images, total, nil
}

func (d *ImageFileDAO) FindByScanPassIdAll(scanPassID uint) ([]models.ImageFile, error) {
	cursor, err := d.collection.Find(context.Background(), bson.M{"scan_pass_id": scanPassID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var images []models.ImageFile
	if err = cursor.All(context.Background(), &images); err != nil {
		return nil, err
	}

	return images, nil
}
