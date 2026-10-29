package migrations

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func SeedSites(ctx context.Context, db *mongo.Database) error {
	_, err := db.Collection("site").InsertMany(ctx, []any{
		bson.M{"siteName": "wanted", "postingUrlFormat": "https://www.wanted.co.kr/wd/%s"},
		bson.M{"siteName": "jumpit", "postingUrlFormat": "https://jumpit.saramin.co.kr/position/%s"},
	})
	return err
}
