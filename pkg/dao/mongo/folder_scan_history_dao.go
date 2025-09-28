package mongo

import (
	"context"
	"fmt"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type FolderScanHistoryDAO struct {
	collection *mongo.Collection
}

func NewFolderScanHistoryDAO(injector *do.Injector) (interfaces.FolderScanHistoryDAO, error) {
	db := do.MustInvoke[*mongo.Database](injector)
	return &FolderScanHistoryDAO{collection: db.Collection("folder_scan_histories")}, nil
}

func (d *FolderScanHistoryDAO) Find(folderPath string) (*models.FolderScanHistory, error) {
	var history models.FolderScanHistory
	err := d.collection.FindOne(context.Background(), bson.M{"folder_path": folderPath}).Decode(&history)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil // Return nil for not found, not an error
		}
		return nil, fmt.Errorf("failed to find folder scan history for path %s: %w", folderPath, err)
	}
	return &history, nil
}

func (d *FolderScanHistoryDAO) CreateOrUpdate(history *models.FolderScanHistory) error {
	opts := options.Replace().SetUpsert(true)
	_, err := d.collection.ReplaceOne(context.Background(), bson.M{"folder_path": history.FolderPath}, history, opts)
	if err != nil {
		return fmt.Errorf("failed to save folder scan history for path %s: %w", history.FolderPath, err)
	}
	return nil
}

func (d *FolderScanHistoryDAO) Delete(folderPath string) error {
	_, err := d.collection.DeleteOne(context.Background(), bson.M{"folder_path": folderPath})
	if err != nil {
		return fmt.Errorf("failed to delete folder scan history for path %s: %w", folderPath, err)
	}
	return nil
}