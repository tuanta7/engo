package mongorepo

import (
	"context"
	"errors"
	"time"

	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
	"go.mongodb.org/mongo-driver/v2/bson"
	mongodb "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type OHLCRepository struct {
	collection *mongodb.Collection
}

func NewOHLCRepository(collection *mongodb.Collection) *OHLCRepository {
	return &OHLCRepository{
		collection: collection,
	}
}

func (r *OHLCRepository) GetOHLC(
	ctx context.Context,
	symbol string,
	resolution lightspeed.Resolution,
	startTime, endTime int64,
) ([]*domain.OHLC, error) {
	filter := bson.D{
		{Key: "symbol", Value: symbol},
		{Key: "resolution", Value: string(resolution)},
		{Key: "openTime", Value: bson.D{
			{Key: "$gte", Value: time.Unix(startTime, 0).UTC()},
			{Key: "$lt", Value: time.Unix(endTime, 0).UTC()},
		}},
	}

	cursor, err := r.collection.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "openTime", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var candles []*domain.OHLC
	if err := cursor.All(ctx, &candles); err != nil {
		return nil, err
	} else if candles == nil {
		candles = []*domain.OHLC{}
	}
	return candles, nil
}

func (r *OHLCRepository) SaveOHLC(ctx context.Context, candle domain.OHLC) error {
	if r == nil || r.collection == nil {
		return errors.New("OHLC repository collection is nil")
	}

	filter := bson.D{
		{Key: "symbol", Value: candle.Symbol},
		{Key: "resolution", Value: candle.Resolution},
		{Key: "openTime", Value: candle.OpenTime},
	}
	_, err := r.collection.ReplaceOne(ctx, filter, candle, options.Replace().SetUpsert(true))
	return err
}
