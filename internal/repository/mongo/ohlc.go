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

func (r *OHLCRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateOne(ctx, mongodb.IndexModel{
		Keys: bson.D{
			{Key: "symbol", Value: 1},
			{Key: "resolution", Value: 1},
			{Key: "openTime", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	})
	return err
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

	_, err := r.collection.ReplaceOne(ctx, ohlcIdentity(candle), candle, options.Replace().SetUpsert(true))
	return err
}

// SaveManyOHLC upserts candles in one unordered bulk write.
func (r *OHLCRepository) SaveManyOHLC(ctx context.Context, candles []domain.OHLC) error {
	if len(candles) == 0 {
		return nil
	}

	models := make([]mongodb.WriteModel, len(candles))
	for i, c := range candles {
		models[i] = mongodb.NewReplaceOneModel().
			SetFilter(ohlcIdentity(c)).
			SetReplacement(c).
			SetUpsert(true)
	}
	_, err := r.collection.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
	return err
}

// GetLatestOHLC returns the stored OHLC with the latest open time, and false when
// there is none.
func (r *OHLCRepository) GetLatestOHLC(
	ctx context.Context,
	symbol string,
	resolution lightspeed.Resolution,
) (domain.OHLC, bool, error) {
	filter := bson.D{
		{Key: "symbol", Value: symbol},
		{Key: "resolution", Value: string(resolution)},
	}
	opts := options.FindOne().SetSort(bson.D{{Key: "openTime", Value: -1}})

	var candle domain.OHLC
	err := r.collection.FindOne(ctx, filter, opts).Decode(&candle)
	if errors.Is(err, mongodb.ErrNoDocuments) {
		return domain.OHLC{}, false, nil
	}
	if err != nil {
		return domain.OHLC{}, false, err
	}
	return candle, true, nil
}

// ohlcIdentity matches the one stored OHLC per symbol, resolution and period.
func ohlcIdentity(c domain.OHLC) bson.D {
	return bson.D{
		{Key: "symbol", Value: c.Symbol},
		{Key: "resolution", Value: c.Resolution},
		{Key: "openTime", Value: c.OpenTime},
	}
}
