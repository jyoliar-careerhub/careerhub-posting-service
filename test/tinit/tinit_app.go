package tinit

import (
	"context"
	"fmt"
	"testing"

	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/app"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	providerPort  int
	scannerPort   int
	restApiPort   int
	suggesterPort int
)

func RunTestApp(t *testing.T) context.CancelFunc {
	db := InitDB(t)
	ctx, cancelFunc := context.WithCancel(context.Background())

	actualPorts, _, err := app.RunWithDB(ctx, db, app.GrpcPorts{})
	require.NoError(t, err)

	providerPort = actualPorts.ProviderPort
	scannerPort = actualPorts.ScannerPort
	restApiPort = actualPorts.RestApiPort
	suggesterPort = actualPorts.SuggesterPort

	return cancelFunc
}

func InitGrpcClient(t *testing.T, port int) *grpc.ClientConn {
	target := fmt.Sprintf("localhost:%d", port)
	client, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	return client
}
