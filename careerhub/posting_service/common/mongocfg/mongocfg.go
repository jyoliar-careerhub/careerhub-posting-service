package mongocfg

import (
	"context"
	"errors"
	"time"

	"github.com/jae2274/careerhub-posting-service/careerhub/posting_service/common/vars"
	"github.com/jae2274/goutils/terr"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func NewDatabase(uri string, dbName string, dbUser *vars.DBUser, authMechanism *string, authSource *string) (*mongo.Database, error) {
	ctx := context.Background()

	clientOptions := options.Client().ApplyURI(uri)
	clientOptions.SetMaxConnIdleTime(20 * time.Second)
	clientOptions.SetTimeout(20 * time.Second)
	clientOptions.SetMinPoolSize(3)

	if cred := buildCredential(dbUser, authMechanism, authSource); cred != nil {
		clientOptions.SetAuth(*cred)
	}

	return newDatabase(ctx, clientOptions, dbName)
}

func buildCredential(dbUser *vars.DBUser, authMechanism *string, authSource *string) *options.Credential {
	if dbUser == nil && authMechanism == nil && authSource == nil {
		return nil
	}

	cred := &options.Credential{}
	if dbUser != nil {
		cred.Username = dbUser.Username
		cred.Password = dbUser.Password
	}
	if authMechanism != nil {
		cred.AuthMechanism = *authMechanism
	}
	if authSource != nil {
		cred.AuthSource = *authSource
	}
	return cred
}

func newDatabase(ctx context.Context, clientOptions *options.ClientOptions, dbName string) (*mongo.Database, error) {
	client, err := mongo.Connect(clientOptions)

	if err != nil {
		return nil, terr.Wrap(err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, terr.Wrap(err)
	}

	return client.Database(dbName), nil
}

func InitCollections(db *mongo.Database, models ...MongoDBModel) (map[string]*mongo.Collection, error) {
	collections := make(map[string]*mongo.Collection)

	errs := []error{}

	for _, model := range models {
		err := initCollection(db, collections, model)
		if err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return nil, terr.Wrap(errors.Join(errs...))
	}

	return collections, nil
}

func initCollection(db *mongo.Database, collections map[string]*mongo.Collection, model MongoDBModel) error {
	col := db.Collection(model.Collection())
	err := CheckIndexViaCollection(col, model)
	if err != nil {
		return err
	}
	collections[model.Collection()] = col

	return nil
}
