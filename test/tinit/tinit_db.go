package tinit

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"

	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/common/mongocfg"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/common/vars"
	"github.com/jyoliar-careerhub/careerhub-posting-service/internal/migration/migrations"
	"github.com/jyoliar-go/schemamigrate"
	schemamongo "github.com/jyoliar-go/schemamigrate/mongo"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	mongoOnce    sync.Once
	mongoConnStr string
)

func setupContainer(t *testing.T) {
	t.Helper()
	mongoOnce.Do(func() {
		if uri := os.Getenv("MONGO_URI"); uri != "" {
			mongoConnStr = uri
			return
		}

		ctx := context.Background()
		container, err := mongodb.Run(ctx, "mongo:8")
		require.NoError(t, err)

		connStr, err := container.ConnectionString(ctx)
		require.NoError(t, err)

		mongoConnStr = connStr
		os.Setenv("MONGO_URI", connStr)
	})
}

func InitDB(t *testing.T) *mongo.Database {
	setupContainer(t)

	envVars, err := vars.Variables()
	checkError(t, err)

	db, err := mongocfg.NewDatabase(mongoConnStr, envVars.DbName, envVars.DBUser, envVars.MongoAuthMechanism, envVars.MongoAuthSource)
	checkError(t, err)

	err = db.Drop(context.TODO())
	checkError(t, err)

	store := schemamongo.New(db)
	runner, err := schemamigrate.NewRunner(db, store, migrations.All())
	checkError(t, err)

	err = runner.Run(context.TODO())
	checkError(t, err)

	return db
}

func checkError(t *testing.T, err error) {
	if err != nil {
		_, file, line, _ := runtime.Caller(1)
		fmt.Printf("%s:%d\n", file, line)
		t.Error(err)
		t.FailNow()
	}
}
