package mongo

import (
	"context"

	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/interfaces"
	"github.com/szehnder/imagehoarder/pkg/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type PotentialMatchDetailsDAO struct {
	collection *mongo.Collection
}

func NewPotentialMatchDetailsDAO(injector *do.Injector) (interfaces.PotentialMatchDetailsDAO, error) {
	db := do.MustInvoke[*mongo.Database](injector)
	return &PotentialMatchDetailsDAO{
		collection: db.Collection("potential_match_details"),
	}, nil
}

func (pmd *PotentialMatchDetailsDAO) FindByScanPassId(scanPassID int64) ([]models.PotentialMatchDetails, error) {
	var potentialMatchDetails []models.PotentialMatchDetails

	filter := bson.M{
		"$or": []bson.M{
			{"target_scan_pass_id": scanPassID},
			{"match_scan_pass_id": scanPassID},
		},
	}

	cursor, err := pmd.collection.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	err = cursor.All(context.Background(), &potentialMatchDetails)
	return potentialMatchDetails, err
}
