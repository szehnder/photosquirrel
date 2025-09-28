package mongo

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ScanPassDAO struct {
	collection *mongo.Collection
}

func NewScanPassDAO(injector *do.Injector) (interfaces.ScanPassDAO, error) {
	db := do.MustInvoke[*mongo.Database](injector)
	return &ScanPassDAO{
		collection: db.Collection("scan_passes"),
	}, nil
}

func (dao *ScanPassDAO) Find(id uint) (models.ScanPass, error) {
	var scanPass models.ScanPass
	objectID, err := primitive.ObjectIDFromHex(fmt.Sprintf("%d", id))
	if err != nil {
		return scanPass, err
	}

	err = dao.collection.FindOne(context.Background(), bson.M{"_id": objectID}).Decode(&scanPass)
	return scanPass, err
}

func (dao *ScanPassDAO) FindAll(includeArchive bool) ([]models.ScanPass, error) {
	var scanPasses []models.ScanPass
	filter := bson.M{}
	if !includeArchive {
		filter["archived_at"] = bson.M{"$exists": false}
	}

	cursor, err := dao.collection.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	err = cursor.All(context.Background(), &scanPasses)
	return scanPasses, err
}

func (dao *ScanPassDAO) FindMostRecent() (models.ScanPass, error) {
	var scanPass models.ScanPass
	filter := bson.M{"archived_at": bson.M{"$exists": false}}

	opts := options.FindOne().SetSort(bson.M{"_id": -1})
	err := dao.collection.FindOne(context.Background(), filter, opts).Decode(&scanPass)
	return scanPass, err
}

func (dao *ScanPassDAO) Archive(id uint) error {
	objectID, err := primitive.ObjectIDFromHex(fmt.Sprintf("%d", id))
	if err != nil {
		return err
	}

	_, err = dao.collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{"$set": bson.M{"archived_at": time.Now()}},
	)
	return err
}
