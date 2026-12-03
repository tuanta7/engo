package mongorepo

import (
	"github.com/tuanta7/engo/internal/domain"
	"github.com/tuanta7/engo/pkg/lightspeed"
	mongodb "go.mongodb.org/mongo-driver/v2/mongo"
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
	symbol string,
	resolution lightspeed.Resolution,
	startTime, endTime int64,
) ([]*domain.OHLC, error) {
	// Implement the logic to retrieve OHLC data from MongoDB based on the provided parameters.
	return nil, nil
}
