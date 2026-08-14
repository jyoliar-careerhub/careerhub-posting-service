package suggester

import (
	"context"
	"net"

	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/suggester/repo"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/suggester/suggester_grpc"
	suggesterserver "github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/suggester/suggester_server"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/utils"
	"github.com/jae2274/goutils/llog"
	"github.com/jae2274/goutils/terr"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"google.golang.org/grpc"
)

func Serve(ctx context.Context, listener net.Listener, db *mongo.Database) error {
	suggesterGrpcServer := suggesterserver.NewSuggesterService(repo.NewPostingRepo(db))

	llog.Msg("Starting suggester grpc server...").Data("port", listener.Addr().(*net.TCPAddr).Port).Log(ctx)

	grpcServer := grpc.NewServer(utils.Middlewares()...)
	suggester_grpc.RegisterPostingServer(grpcServer, suggesterGrpcServer)

	err := grpcServer.Serve(listener)
	if err != nil {
		return terr.Wrap(err)
	}

	return nil
}
