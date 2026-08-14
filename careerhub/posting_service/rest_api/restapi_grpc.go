package restapi

import (
	"context"
	"net"

	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/rest_api/apirepo"
	restapi_grpc "github.com/jyoliar-careerhub/careerhub-posting-service/api/restapi"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/rest_api/restapi_server"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/utils"
	"github.com/jae2274/goutils/llog"
	"github.com/jae2274/goutils/terr"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"google.golang.org/grpc"
)

func Serve(ctx context.Context, listener net.Listener, db *mongo.Database) error {
	jobPostingRepo := apirepo.NewJobPostingRepo(db)
	categoryRepo := apirepo.NewCategoryRepo(db)
	skillRepo := apirepo.NewSkillRepo(db)
	companyRepo := apirepo.NewCompanyRepo(db)
	siteRepo := apirepo.NewSiteRepo(db)

	restApiService := restapi_server.NewRestApiService(jobPostingRepo, categoryRepo, skillRepo, companyRepo, siteRepo)

	llog.Msg("Starting restAPI grpc server").Level(llog.INFO).Data("port", listener.Addr().(*net.TCPAddr).Port).Log(ctx)

	grpcServer := grpc.NewServer(utils.Middlewares()...)
	restapi_grpc.RegisterRestApiGrpcServer(grpcServer, restApiService)

	err := grpcServer.Serve(listener)
	if err != nil {
		return terr.Wrap(err)
	}

	return nil
}
