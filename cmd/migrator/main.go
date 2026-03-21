package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/jae2274/careerhub-posting-service/careerhub/posting_service/common/mongocfg"
	"github.com/jae2274/careerhub-posting-service/careerhub/posting_service/common/vars"
	"github.com/jae2274/careerhub-posting-service/internal/migration/migrations"
	"github.com/jyoliar-go/schemamigrate"
	schemamongo "github.com/jyoliar-go/schemamigrate/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	db, err := initDB()
	if err != nil {
		log.Fatalf("MongoDB 연결 실패: %v", err)
	}

	store := schemamongo.New(db)
	runner, err := schemamigrate.NewRunner(db, store, migrations.All(),
		schemamigrate.WithLogger[*mongo.Database](slog.Default()),
	)
	if err != nil {
		log.Fatalf("Runner 생성 실패: %v", err)
	}

	if err := runner.Run(ctx); err != nil {
		log.Fatalf("마이그레이션 실패: %v", err)
	}
}

func initDB() (*mongo.Database, error) {
	mongoUri := mustEnv("MONGO_URI")
	dbName := mustEnv("DB_NAME")

	mongoAuthMechanism := optionalEnv("MONGO_AUTH_MECHANISM")
	mongoAuthSource := optionalEnv("MONGO_AUTH_SOURCE")

	dbUsername := optionalEnv("DB_USERNAME")
	dbPassword := optionalEnv("DB_PASSWORD")

	var dbUser *vars.DBUser
	if dbUsername != nil && dbPassword != nil {
		dbUser = &vars.DBUser{
			Username: *dbUsername,
			Password: *dbPassword,
		}
	}

	return mongocfg.NewDatabase(mongoUri, dbName, dbUser, mongoAuthMechanism, mongoAuthSource)
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("환경변수 %s가 설정되지 않음", key)
	}
	return v
}

func optionalEnv(key string) *string {
	v := os.Getenv(key)
	if v == "" {
		return nil
	}
	return &v
}
