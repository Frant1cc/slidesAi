package repositories

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"slidesAi/internal/db"
	"slidesAi/internal/models"
)

type PresentationRepository struct{}

func NewPresentationRepository() *PresentationRepository {
	return &PresentationRepository{}
}

func (r *PresentationRepository) collection() *mongo.Collection {
	return db.GetCollection("presentations")
}

func (r *PresentationRepository) Create(ctx context.Context, p *models.Presentation) (*mongo.InsertOneResult, error) {
	p.CreatedAt = time.Now().Unix()
	return r.collection().InsertOne(ctx, p)
}

func (r *PresentationRepository) FindByUserID(ctx context.Context, userID string) ([]models.Presentation, error) {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, err
	}

	cursor, err := r.collection().Find(ctx, bson.M{"user_id": oid})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var presentations []models.Presentation
	if err := cursor.All(ctx, &presentations); err != nil {
		return nil, err
	}
	return presentations, nil
}

func (r *PresentationRepository) FindByID(ctx context.Context, id string) (*models.Presentation, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var p models.Presentation
	err = r.collection().FindOne(ctx, bson.M{"_id": oid}).Decode(&p)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PresentationRepository) Delete(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	_, err = r.collection().DeleteOne(ctx, bson.M{"_id": oid})
	return err
}
