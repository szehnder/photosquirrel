package mongo

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type PotentialMatchDAO struct {
	collection *mongo.Collection
}

func NewPotentialMatchDAO(injector *do.Injector) (interfaces.PotentialMatchDAO, error) {
	db := do.MustInvoke[*mongo.Database](injector)
	return &PotentialMatchDAO{
		collection: db.Collection("potential_matches"),
	}, nil
}

func (dao *PotentialMatchDAO) Ignore(ID int64) error {
	objectID, err := primitive.ObjectIDFromHex(fmt.Sprintf("%d", ID))
	if err != nil {
		return err
	}

	_, err = dao.collection.UpdateOne(
		context.Background(),
		bson.M{"_id": objectID},
		bson.M{"$set": bson.M{"ignored_at": time.Now()}},
	)
	return err
}

func (dao *PotentialMatchDAO) Archive(ID int64) error {
	objectID, err := primitive.ObjectIDFromHex(fmt.Sprintf("%d", ID))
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
