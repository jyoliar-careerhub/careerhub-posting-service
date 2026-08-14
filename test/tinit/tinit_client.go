package tinit

import (
	"testing"

	provider_grpc "github.com/jyoliar-careerhub/careerhub-posting-service/api/provider"
	restapi_grpc "github.com/jyoliar-careerhub/careerhub-posting-service/api/restapi"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/suggester/suggester_grpc"
)

func InitSuggesterClient(t *testing.T) suggester_grpc.PostingClient {
	conn := InitGrpcClient(t, suggesterPort)
	return suggester_grpc.NewPostingClient(conn)
}

func InitRestapiGrpcClient(t *testing.T) restapi_grpc.RestApiGrpcClient {
	conn := InitGrpcClient(t, restApiPort)
	return restapi_grpc.NewRestApiGrpcClient(conn)
}

func InitProviderGrpcClient(t *testing.T) provider_grpc.ProviderGrpcClient {
	conn := InitGrpcClient(t, providerPort)
	return provider_grpc.NewProviderGrpcClient(conn)
}
