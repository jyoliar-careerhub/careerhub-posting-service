package mongocfg

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/common/vars"
	"github.com/jae2274/goutils/terr"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func NewDatabase(uri string, dbName *string, dbUser *vars.DBUser, authMechanism *string, authSource *string) (*mongo.Database, error) {
	ctx := context.Background()

	resolvedDBName, err := resolveDBName(uri, dbName)
	if err != nil {
		return nil, err
	}

	clientOptions := options.Client().ApplyURI(uri)
	clientOptions.SetMaxConnIdleTime(20 * time.Second)
	clientOptions.SetTimeout(20 * time.Second)
	clientOptions.SetMinPoolSize(3)

	if cred := buildCredential(dbUser, authMechanism, authSource); cred != nil {
		clientOptions.SetAuth(*cred)
	}

	return newDatabase(ctx, clientOptions, resolvedDBName)
}

func resolveDBName(uri string, dbName *string) (string, error) {
	if dbName != nil {
		return *dbName, nil
	}

	parsed, err := url.Parse(uri)
	if err != nil {
		return "", fmt.Errorf("failed to parse MONGO_URI: %w", err)
	}

	db := strings.TrimPrefix(parsed.Path, "/")
	if db == "" {
		return "", fmt.Errorf("DB_NAME is not set and MONGO_URI does not contain a database name")
	}

	return db, nil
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
