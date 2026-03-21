package migrations

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func CreateInitialIndexes(ctx context.Context, db *mongo.Database) error {
	// jobPostingInfo: 사이트+공고ID 유니크
	if _, err := db.Collection("jobPostingInfo").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "jobPostingId.site", Value: 1},
			{Key: "jobPostingId.postingId", Value: 1},
		},
		Options: options.Index().SetName("jobPostingId.site_1_jobPostingId.postingId_1").SetUnique(true),
	}); err != nil {
		return err
	}

	// company: 사이트+회사ID 유니크
	if _, err := db.Collection("company").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "siteCompanies.site", Value: 1},
			{Key: "siteCompanies.companyId", Value: 1},
		},
		Options: options.Index().SetName("siteCompanies.site_1_siteCompanies.companyId_1").SetUnique(true),
	}); err != nil {
		return err
	}

	// skill: defaultName 유니크 + skillNames 유니크
	if _, err := db.Collection("skill").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "defaultName", Value: 1}},
			Options: options.Index().SetName("defaultName_1").SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "skillNames", Value: 1}},
			Options: options.Index().SetName("skillNames_1").SetUnique(true),
		},
	}); err != nil {
		return err
	}

	// skillName: name 유니크
	if _, err := db.Collection("skillName").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "name", Value: 1}},
		Options: options.Index().SetName("name_1").SetUnique(true),
	}); err != nil {
		return err
	}

	// category: 사이트+이름 유니크
	if _, err := db.Collection("category").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "site", Value: 1},
			{Key: "name", Value: 1},
		},
		Options: options.Index().SetName("site_1_name_1").SetUnique(true),
	}); err != nil {
		return err
	}

	// site: siteName 유니크
	if _, err := db.Collection("site").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "siteName", Value: 1}},
		Options: options.Index().SetName("siteName_1").SetUnique(true),
	}); err != nil {
		return err
	}

	return nil
}
