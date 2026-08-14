package app

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/common/domain/category"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/common/domain/company"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/common/domain/jobposting"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/common/domain/site"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/common/domain/skill"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/common/mongocfg"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/common/vars"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/observability"
	providergrpc "github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/provider_grpc"
	restapi "github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/rest_api"
	scannergrpc "github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/scanner_grpc"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/suggester"
	"github.com/jyoliar-careerhub/careerhub-posting-service/internal/migration/migrations"
	"github.com/jae2274/goutils/llog"
	"github.com/jae2274/goutils/mw"
	"github.com/jyoliar-go/schemamigrate"
	schemamongo "github.com/jyoliar-go/schemamigrate/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	app     = "posting-service"
	service = "careerhub"

	ctxKeyTraceID = string(mw.CtxKeyTraceID)
)

type GrpcPorts struct {
	ProviderPort  int
	ScannerPort   int
	RestApiPort   int
	SuggesterPort int
}

func Run(ctx context.Context) {
	err := initLogger(ctx)
	checkErr(ctx, err)

	shutdownTracer, err := observability.InitTracer(ctx)
	checkErr(ctx, err)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if shutdownErr := shutdownTracer(shutdownCtx); shutdownErr != nil {
			llog.LogErr(ctx, shutdownErr)
		}
	}()

	runMode := os.Getenv("RUN_MODE")
	if runMode != "app" && runMode != "migrate" {
		checkErr(ctx, fmt.Errorf("RUN_MODE must be 'app' or 'migrate', got '%s'", runMode))
	}

	dbVars, err := vars.DBVariables()
	checkErr(ctx, err)

	db, err := mongocfg.NewDatabase(dbVars.MongoUri, dbVars.DbName, dbVars.DBUser, dbVars.MongoAuthMechanism, dbVars.MongoAuthSource)
	checkErr(ctx, err)

	if runMode == "migrate" {
		llog.Info(ctx, "Start Migration")
		migrateCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()

		store := schemamongo.New(db)
		runner, runnerErr := schemamigrate.NewRunner(db, store, migrations.All(),
			schemamigrate.WithLogger[*mongo.Database](slog.Default()),
		)
		checkErr(ctx, runnerErr)
		checkErr(ctx, runner.Run(migrateCtx))

		llog.Info(ctx, "Migration completed")
		return
	}

	llog.Info(ctx, "Start Application")

	envVars, err := vars.Variables()
	checkErr(ctx, err)

	ports := GrpcPorts{
		ProviderPort:  envVars.ProviderGrpcPort,
		ScannerPort:   envVars.ScannerGrpcPort,
		RestApiPort:   envVars.RestApiGrpcPort,
		SuggesterPort: envVars.SuggesterGrpcPort,
	}

	_, runErr, err := RunWithDB(ctx, db, ports)
	checkErr(ctx, err)

	select {
	case <-ctx.Done():
		llog.Info(ctx, "Finish Application")
	case err := <-runErr:
		checkErr(ctx, err)
	}
}

func initLogger(ctx context.Context) error {
	llog.SetMetadata("service", service)
	llog.SetMetadata("app", app)
	// OTel gRPC interceptor가 ctx에 박는 키를 로그에 자동 부착. 기존 grpcmw가 발급하던 UUID 대신 OTel TraceID(32 hex).
	llog.SetDefaultContextData(ctxKeyTraceID)
	llog.SetDefaultContextData(observability.SpanIDCtxKey)

	hostname, err := os.Hostname()
	if err != nil {
		return err
	}

	llog.SetMetadata("hostname", hostname)

	return nil
}

func RunWithDB(ctx context.Context, db *mongo.Database, ports GrpcPorts) (*GrpcPorts, <-chan error, error) {
	_, err := mongocfg.InitCollections(db, &jobposting.JobPostingInfo{}, &company.Company{}, &skill.Skill{}, &skill.SkillName{}, &category.Category{}, &site.Site{})
	if err != nil {
		return nil, nil, err
	}

	actualPorts := &GrpcPorts{}
	runErr := make(chan error, 4)

	providerListener, err := net.Listen("tcp", fmt.Sprintf(":%d", ports.ProviderPort))
	if err != nil {
		return nil, nil, err
	}
	actualPorts.ProviderPort = providerListener.Addr().(*net.TCPAddr).Port

	scannerListener, err := net.Listen("tcp", fmt.Sprintf(":%d", ports.ScannerPort))
	if err != nil {
		return nil, nil, err
	}
	actualPorts.ScannerPort = scannerListener.Addr().(*net.TCPAddr).Port

	restapiListener, err := net.Listen("tcp", fmt.Sprintf(":%d", ports.RestApiPort))
	if err != nil {
		return nil, nil, err
	}
	actualPorts.RestApiPort = restapiListener.Addr().(*net.TCPAddr).Port

	suggesterListener, err := net.Listen("tcp", fmt.Sprintf(":%d", ports.SuggesterPort))
	if err != nil {
		return nil, nil, err
	}
	actualPorts.SuggesterPort = suggesterListener.Addr().(*net.TCPAddr).Port

	go func() { runErr <- providergrpc.Serve(ctx, providerListener, db) }()
	go func() { runErr <- scannergrpc.Serve(ctx, scannerListener, db) }()
	go func() { runErr <- restapi.Serve(ctx, restapiListener, db) }()
	go func() { runErr <- suggester.Serve(ctx, suggesterListener, db) }()

	return actualPorts, runErr, nil
}

func checkErr(ctx context.Context, err error) {
	if err != nil {
		llog.LogErr(ctx, err)
		os.Exit(1)
	}
}
