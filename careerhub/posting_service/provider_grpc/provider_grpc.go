package providergrpc

import (
	"context"
	"net"

	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/provider_grpc/gServer"
	provider_grpc "github.com/jyoliar-careerhub/careerhub-posting-service/api/provider"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/provider_grpc/rpcRepo"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/provider_grpc/rpcService"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/utils"
	"github.com/jae2274/goutils/llog"
	"github.com/jae2274/goutils/terr"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"google.golang.org/grpc"
)

func Serve(ctx context.Context, listener net.Listener, db *mongo.Database) error {
	jobPostingRepo := rpcRepo.NewJobPostingRepo(db)
	companyRepo := rpcRepo.NewCompanyRepo(db)
	skillRepo := rpcRepo.NewSkillRepo(db)
	skillNameRepo := rpcRepo.NewSkillNameRepo(db)
	categoryRepo := rpcRepo.NewCategoryRepo(db)

	providerGrpcServer := gServer.NewProviderGrpcServer(
		rpcService.NewJobPostingService(jobPostingRepo),
		rpcService.NewCompanyService(companyRepo),
		rpcService.NewSkillService(skillRepo, skillNameRepo),
		rpcService.NewCategoryService(categoryRepo),
	)

	llog.Msg("Starting provider grpc server...").Data("port", listener.Addr().(*net.TCPAddr).Port).Log(ctx)

	grpcServer := grpc.NewServer(utils.Middlewares()...)
	provider_grpc.RegisterProviderGrpcServer(grpcServer, providerGrpcServer)

	err := grpcServer.Serve(listener)
	if err != nil {
		return terr.Wrap(err)
	}

	return nil
}
