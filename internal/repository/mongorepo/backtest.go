package mongorepo

import (
	"context"
	"errors"

	"github.com/tuanta7/engo/internal/usecase/backtest"
	"go.mongodb.org/mongo-driver/v2/bson"
	mongodb "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	backtestCollection = "backtests"
	createdAtField     = "createdat"
)

type BacktestRepository struct {
	runs *mongodb.Collection
}

func NewBacktestRepository(database *mongodb.Database) *BacktestRepository {
	return &BacktestRepository{runs: database.Collection(backtestCollection)}
}

func (r *BacktestRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.runs.Indexes().CreateOne(ctx, mongodb.IndexModel{Keys: bson.D{{Key: createdAtField, Value: -1}}})
	return err
}

func (r *BacktestRepository) SaveRun(ctx context.Context, run backtest.Run) error {
	_, err := r.runs.InsertOne(ctx, run)
	return err
}

func (r *BacktestRepository) GetRun(ctx context.Context, id string) (backtest.Run, error) {
	var run backtest.Run
	err := r.runs.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&run)
	if errors.Is(err, mongodb.ErrNoDocuments) {
		return backtest.Run{}, backtest.ErrNotFound
	}
	return run, err
}

func (r *BacktestRepository) ListRecentRuns(ctx context.Context, limit int) ([]backtest.Run, error) {
	cursor, err := r.runs.Find(ctx, bson.D{}, options.Find().
		SetSort(bson.D{{Key: createdAtField, Value: -1}}).
		SetLimit(int64(limit)).
		SetProjection(bson.D{{Key: "result.positions", Value: 0}, {Key: "result.equity", Value: 0}}))
	if err != nil {
		return nil, err
	}
	runs := []backtest.Run{}
	if err := cursor.All(ctx, &runs); err != nil {
		return nil, err
	}
	return runs, nil
}
