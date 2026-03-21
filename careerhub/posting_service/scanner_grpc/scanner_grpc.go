package scannergrpc

import (
	"context"
	"net"

	"github.com/jae2274/careerhub-posting-service/careerhub/posting_service/scanner_grpc/repo"
	"github.com/jae2274/careerhub-posting-service/careerhub/posting_service/scanner_grpc/scanner_grpc"
	"github.com/jae2274/careerhub-posting-service/careerhub/posting_service/scanner_grpc/scanner_server"
	"github.com/jae2274/careerhub-posting-service/careerhub/posting_service/utils"
	"github.com/jae2274/goutils/llog"
	"github.com/jae2274/goutils/terr"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"google.golang.org/grpc"
)

func Serve(ctx context.Context, listener net.Listener, db *mongo.Database) error {
	jobPostingRepo := repo.NewJobPostingRepo(db)
	skillNameRepo := repo.NewSkillNameRepo(db)

	scannerGrpcServer := scanner_server.NewScannerServer(skillNameRepo, jobPostingRepo)

	llog.Msg("Starting scanner grpc server...").Data("port", listener.Addr().(*net.TCPAddr).Port).Log(ctx)

	grpcServer := grpc.NewServer(utils.Middlewares()...)
	scanner_grpc.RegisterScannerGrpcServer(grpcServer, scannerGrpcServer)

	err := grpcServer.Serve(listener)
	if err != nil {
		return terr.Wrap(err)
	}

	return nil
}
