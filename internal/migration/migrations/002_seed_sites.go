package migrations

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func SeedSites(ctx context.Context, db *mongo.Database) error {
	// site: siteName 기준 upsert — 손으로 넣은 문서가 이미 있어도 정본 포맷으로 맞춘다
	sites := []bson.M{
		{"siteName": "wanted", "postingUrlFormat": "https://www.wanted.co.kr/wd/%s"},
		{"siteName": "jumpit", "postingUrlFormat": "https://jumpit.saramin.co.kr/position/%s"},
	}

	for _, s := range sites {
		if _, err := db.Collection("site").UpdateOne(ctx,
			bson.M{"siteName": s["siteName"]},
			bson.M{"$set": s},
			options.UpdateOne().SetUpsert(true),
		); err != nil {
			return err
		}
	}

	return nil
}
