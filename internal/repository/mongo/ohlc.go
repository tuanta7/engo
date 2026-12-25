package mongorepo

import (
	"context"
	"errors"
	"slices"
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

func (r *OHLCRepository) GetSymbols(ctx context.Context, resolution lightspeed.Resolution) ([]string, error) {
	symbols := []string{}
	filter := bson.D{{Key: "resolution", Value: string(resolution)}}
	if err := r.collection.Distinct(ctx, "symbol", filter).Decode(&symbols); err != nil {
		return nil, err
	}
	slices.Sort(symbols)
	return symbols, nil
}

func (r *OHLCRepository) GetOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, from, to int64) ([]*domain.OHLC, error) {
	filter := bson.D{
		{Key: "symbol", Value: symbol},
		{Key: "resolution", Value: string(resolution)},
		{Key: "openTime", Value: bson.D{
			{Key: "$gte", Value: time.Unix(from, 0).UTC()},
			{Key: "$lt", Value: time.Unix(to, 0).UTC()},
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

func (r *OHLCRepository) GetLatestOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution) (domain.OHLC, bool, error) {
	filter := bson.D{
		{Key: "symbol", Value: symbol},
		{Key: "resolution", Value: string(resolution)},
	}
	opts := options.FindOne().SetSort(bson.D{{Key: "openTime", Value: -1}})

	var candle domain.OHLC
	err := r.collection.FindOne(ctx, filter, opts).Decode(&candle)
	if errors.Is(err, mongodb.ErrNoDocuments) {
		return domain.OHLC{}, false, nil
	} else if err != nil {
		return domain.OHLC{}, false, err
	}

	return candle, true, nil
}

func (r *OHLCRepository) GetRecentOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, limit int) ([]domain.OHLC, error) {
	filter := bson.D{
		{Key: "symbol", Value: symbol},
		{Key: "resolution", Value: string(resolution)},
	}
	opts := options.Find().SetSort(bson.D{{Key: "openTime", Value: -1}}).SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}

	candles := []domain.OHLC{}
	if err := cursor.All(ctx, &candles); err != nil {
		return nil, err
	}
	slices.Reverse(candles)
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

func (r *OHLCRepository) SaveManyOHLC(ctx context.Context, candles []domain.OHLC) error {
	if len(candles) == 0 {
		return nil
	}

	models := make([]mongodb.WriteModel, len(candles))
	for i, c := range candles {
		models[i] = mongodb.NewReplaceOneModel().
			SetFilter(bson.D{
				{Key: "symbol", Value: c.Symbol},
				{Key: "resolution", Value: c.Resolution},
				{Key: "openTime", Value: c.OpenTime},
			}).
			SetReplacement(c).
			SetUpsert(true)
	}
	_, err := r.collection.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
	return err
}
