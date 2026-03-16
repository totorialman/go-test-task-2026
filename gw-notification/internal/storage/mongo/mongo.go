package mongo

import (
	"context"
	"fmt"
	"time"

	"github.com/totorialman/go-test-task-2026/gw-notification/internal/config"
	"github.com/totorialman/go-test-task-2026/gw-notification/internal/storage"
	"github.com/totorialman/go-test-task-2026/gw-notification/pkg/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type mongoRepository struct {
	client     *mongo.Client
	collection *mongo.Collection
}

func NewMongoRepository(cfg *config.Config) (storage.Repository, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return nil, fmt.Errorf("connect to MongoDB: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("ping MongoDB: %w", err)
	}

	collection := client.Database(cfg.MongoDB).Collection(cfg.MongoCollection)

	if err := createIndexes(collection); err != nil {
		return nil, fmt.Errorf("create indexes: %w", err)
	}

	return &mongoRepository{
		client:     client,
		collection: collection,
	}, nil
}

func createIndexes(collection *mongo.Collection) error {
	ctx := context.Background()

	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "user_id", Value: 1}},
			Options: options.Index().SetName("user_id_idx"),
		},
		{
			Keys:    bson.D{{Key: "event_id", Value: 1}},
			Options: options.Index().SetName("event_id_idx").SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "timestamp", Value: -1}},
			Options: options.Index().SetName("timestamp_idx"),
		},
		{
			Keys: bson.D{
				{Key: "user_id", Value: 1},
				{Key: "timestamp", Value: -1},
			},
			Options: options.Index().SetName("user_id_timestamp_idx"),
		},
	}

	_, err := collection.Indexes().CreateMany(ctx, indexes)
	return err
}

func (r *mongoRepository) SaveNotification(ctx context.Context, notification *models.LargeTransferNotification) error {
	if notification.Status == "" {
		notification.Status = "processed"
	}
	if notification.ProcessedAt.IsZero() {
		notification.ProcessedAt = time.Now().UTC()
	}
	filter := bson.M{"id": notification.ID}
	
	existing := &models.LargeTransferNotification{}
	err := r.collection.FindOne(ctx, filter).Decode(existing)
	if err == nil {
		return fmt.Errorf("notification with id %s already exists", notification.ID)
	}

	_, err = r.collection.InsertOne(ctx, notification)
	if err != nil {
		return fmt.Errorf("insert notification: %w", err)
	}

	

	return nil
}

func (r *mongoRepository) GetNotificationByID(ctx context.Context, id string) (*models.LargeTransferNotification, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid ID: %w", err)
	}

	var notification models.LargeTransferNotification
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&notification)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("notification not found")
		}
		return nil, fmt.Errorf("find notification: %w", err)
	}

	return &notification, nil
}

func (r *mongoRepository) GetNotificationsByUserID(ctx context.Context, userID string, limit, offset int64) ([]*models.LargeTransferNotification, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	opts := options.Find().
		SetSkip(offset).
		SetLimit(limit).
		SetSort(bson.D{{Key: "timestamp", Value: -1}})

	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID}, opts)
	if err != nil {
		return nil, fmt.Errorf("find notifications: %w", err)
	}
	defer cursor.Close(ctx)

	var notifications []*models.LargeTransferNotification
	if err := cursor.All(ctx, &notifications); err != nil {
		return nil, fmt.Errorf("decode notifications: %w", err)
	}

	return notifications, nil
}

func (r *mongoRepository) Close() error {
	if r.client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return r.client.Disconnect(ctx)
	}
	return nil
}