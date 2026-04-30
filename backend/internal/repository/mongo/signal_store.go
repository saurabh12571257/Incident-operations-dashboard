package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/saurabhdave/incident-management-system/backend/internal/domain"
	"github.com/saurabhdave/incident-management-system/backend/internal/repository"
)

type SignalStore struct {
	client     *mongo.Client
	collection *mongo.Collection
}

var _ repository.SignalStore = (*SignalStore)(nil)

func NewSignalStore(ctx context.Context, uri, database string) (*SignalStore, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("connect mongo: %w", err)
	}

	return &SignalStore{
		client:     client,
		collection: client.Database(database).Collection("signals"),
	}, nil
}

func (s *SignalStore) Close(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}

func (s *SignalStore) Ping(ctx context.Context) error {
	return s.client.Ping(ctx, nil)
}

func (s *SignalStore) EnsureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "work_item_id", Value: 1}, {Key: "observed_at", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "component_id", Value: 1}, {Key: "observed_at", Value: -1}},
		},
	}

	_, err := s.collection.Indexes().CreateMany(ctx, indexes)
	return err
}

func (s *SignalStore) SaveSignal(ctx context.Context, signal domain.SignalRecord) error {
	document := bson.M{
		"work_item_id":   signal.WorkItemID,
		"component_id":   signal.ComponentID,
		"component_type": signal.ComponentType,
		"summary":        signal.Summary,
		"source":         signal.Source,
		"observed_at":    signal.ObservedAt,
		"payload":        signal.Payload,
		"labels":         signal.Labels,
		"metadata":       signal.Metadata,
		"created_at":     signal.CreatedAt,
	}

	_, err := s.collection.InsertOne(ctx, document)
	return err
}

func (s *SignalStore) ListSignalsByWorkItem(ctx context.Context, workItemID string, limit int64) ([]domain.SignalRecord, error) {
	if limit <= 0 {
		limit = 200
	}

	cursor, err := s.collection.Find(
		ctx,
		bson.M{"work_item_id": workItemID},
		options.Find().SetSort(bson.D{{Key: "observed_at", Value: -1}}).SetLimit(limit),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	signals := make([]domain.SignalRecord, 0)
	for cursor.Next(ctx) {
		var doc struct {
			ID            interface{}            `bson:"_id"`
			WorkItemID    string                 `bson:"work_item_id"`
			ComponentID   string                 `bson:"component_id"`
			ComponentType domain.ComponentType   `bson:"component_type"`
			Summary       string                 `bson:"summary"`
			Source        string                 `bson:"source"`
			ObservedAt    time.Time              `bson:"observed_at"`
			Payload       map[string]any         `bson:"payload"`
			Labels        map[string]string      `bson:"labels"`
			Metadata      map[string]interface{} `bson:"metadata"`
			CreatedAt     time.Time              `bson:"created_at"`
		}

		if err := cursor.Decode(&doc); err != nil {
			return nil, err
		}

		signals = append(signals, domain.SignalRecord{
			ID:            fmt.Sprint(doc.ID),
			WorkItemID:    doc.WorkItemID,
			ComponentID:   doc.ComponentID,
			ComponentType: doc.ComponentType,
			Summary:       doc.Summary,
			Source:        doc.Source,
			ObservedAt:    doc.ObservedAt,
			Payload:       doc.Payload,
			Labels:        doc.Labels,
			Metadata:      doc.Metadata,
			CreatedAt:     doc.CreatedAt,
		})
	}

	return signals, cursor.Err()
}
