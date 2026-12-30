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

const (
	ohlcCollection     = "ohlc"
	ohlcSyncCollection = "ohlc_sync"
)

type OHLCRepository struct {
	ohlc *mongodb.Collection
	sync *mongodb.Collection
}

type ohlcSync struct {
	ReconciledUntil time.Time `bson:"reconciledUntil"`
}

func NewOHLCRepository(database *mongodb.Database) *OHLCRepository {
	return &OHLCRepository{
		ohlc: database.Collection(ohlcCollection),
		sync: database.Collection(ohlcSyncCollection),
	}
}

func (r *OHLCRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.ohlc.Indexes().CreateOne(ctx, mongodb.IndexModel{
		Keys: bson.D{
			{Key: "symbol", Value: 1},
			{Key: "resolution", Value: 1},
			{Key: "openTime", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return err
	}
	_, err = r.sync.Indexes().CreateOne(ctx, mongodb.IndexModel{
		Keys: bson.D{
			{Key: "symbol", Value: 1},
			{Key: "resolution", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	})
	return err
}

func (r *OHLCRepository) ListSymbols(ctx context.Context, resolution lightspeed.Resolution) ([]string, error) {
	symbols := []string{}
	filter := bson.D{{Key: "resolution", Value: string(resolution)}}
	if err := r.ohlc.Distinct(ctx, "symbol", filter).Decode(&symbols); err != nil {
		return nil, err
	}
	slices.Sort(symbols)
	return symbols, nil
}

// ListOHLC returns the periods opening in [from, to), oldest first.
func (r *OHLCRepository) ListOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, from, to time.Time) ([]domain.OHLC, error) {
	return r.find(ctx, rangeFilter(symbol, resolution, from, to), options.Find().SetSort(bson.D{{Key: "openTime", Value: 1}}))
}

func (r *OHLCRepository) CountOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, from, to time.Time) (int64, error) {
	return r.ohlc.CountDocuments(ctx, rangeFilter(symbol, resolution, from, to))
}

// ListRecentOHLC returns the latest limit periods, oldest first.
func (r *OHLCRepository) ListRecentOHLC(ctx context.Context, symbol string, resolution lightspeed.Resolution, limit int) ([]domain.OHLC, error) {
	newestFirst := options.Find().SetSort(bson.D{{Key: "openTime", Value: -1}}).SetLimit(int64(limit))
	ohlc, err := r.find(ctx, seriesFilter(symbol, resolution), newestFirst)
	if err != nil {
		return nil, err
	}
	slices.Reverse(ohlc)
	return ohlc, nil
}

func (r *OHLCRepository) SaveManyOHLC(ctx context.Context, ohlc []domain.OHLC) error {
	if len(ohlc) == 0 {
		return nil
	}

	models := make([]mongodb.WriteModel, len(ohlc))
	for i, o := range ohlc {
		filter := append(seriesFilter(o.Symbol, lightspeed.Resolution(o.Resolution)), bson.E{Key: "openTime", Value: o.OpenTime})
		models[i] = mongodb.NewReplaceOneModel().SetFilter(filter).SetReplacement(o).SetUpsert(true)
	}
	_, err := r.ohlc.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
	return err
}

// GetReconciledUntil returns the zero time for a series never reconciled.
func (r *OHLCRepository) GetReconciledUntil(ctx context.Context, symbol string, resolution lightspeed.Resolution) (time.Time, error) {
	var sync ohlcSync
	err := r.sync.FindOne(ctx, seriesFilter(symbol, resolution)).Decode(&sync)
	if errors.Is(err, mongodb.ErrNoDocuments) {
		return time.Time{}, nil
	}
	return sync.ReconciledUntil, err
}

func (r *OHLCRepository) SaveReconciledUntil(ctx context.Context, symbol string, resolution lightspeed.Resolution, until time.Time) error {
	update := bson.D{{Key: "$set", Value: ohlcSync{ReconciledUntil: until}}}
	_, err := r.sync.UpdateOne(ctx, seriesFilter(symbol, resolution), update, options.UpdateOne().SetUpsert(true))
	return err
}

func (r *OHLCRepository) find(ctx context.Context, filter bson.D, opts *options.FindOptionsBuilder) ([]domain.OHLC, error) {
	cursor, err := r.ohlc.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	ohlc := []domain.OHLC{}
	if err := cursor.All(ctx, &ohlc); err != nil {
		return nil, err
	}
	return ohlc, nil
}

func seriesFilter(symbol string, resolution lightspeed.Resolution) bson.D {
	return bson.D{
		{Key: "symbol", Value: symbol},
		{Key: "resolution", Value: string(resolution)},
	}
}

func rangeFilter(symbol string, resolution lightspeed.Resolution, from, to time.Time) bson.D {
	return append(seriesFilter(symbol, resolution), bson.E{Key: "openTime", Value: bson.D{
		{Key: "$gte", Value: from},
		{Key: "$lt", Value: to},
	}})
}
