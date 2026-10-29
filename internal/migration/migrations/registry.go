package migrations

import (
	"github.com/jyoliar-go/schemamigrate"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type M = schemamigrate.Migration[*mongo.Database]

func All() []M {
	return []M{
		{Version: 1, Name: "create_initial_indexes", Up: CreateInitialIndexes},
		{Version: 2, Name: "seed_sites", Up: SeedSites},
	}
}
