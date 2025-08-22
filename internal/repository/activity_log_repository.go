package repository

import (
	"context"
	"emoshop/internal/model"

	"go.mongodb.org/mongo-driver/mongo"
)

type ActivityLogRepository interface {
	InsertLog(ctx context.Context, input model.ActivityLog) error
}

type activityLogRepository struct {
	db *mongo.Client
}

func NewActivityLogRepository(db *mongo.Client) ActivityLogRepository {
	return &activityLogRepository{db: db}
}

func (r *activityLogRepository) InsertLog(ctx context.Context, input model.ActivityLog) error {
	collection := r.db.Database("emoshop").Collection("activity_logs")
	_, err := collection.InsertOne(ctx, input)
	
	return err
}