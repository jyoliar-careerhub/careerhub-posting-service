package utils

import (
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/observability"
	"github.com/jae2274/goutils/mw/grpcmw"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

// Middlewares는 4개 gRPC 서버(provider/scanner/restapi/suggester)에 공통 적용되는 ServerOption 묶음.
//
// 변경 이력 (Phase 4-B):
//   - 신규: otelgrpc.NewServerHandler() StatsHandler — 모든 RPC에 server span 자동 생성 + W3C TraceContext 추출
//   - 신규: observability.{Unary,Stream}TraceContextLoggerInterceptor — OTel TraceID/SpanID를 goutils llog 호환 ctx 키로 박음
//   - 폐기: grpcmw.GetTraceId{Unary,Stream}MW — UUID 발급 미들웨어, OTel TraceID로 대체됨
//   - 유지: grpcmw.LogErr{Unary,Stream}MW — 에러 로깅, OTel과 무관
func Middlewares() []grpc.ServerOption {
	return []grpc.ServerOption{
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			observability.UnaryTraceContextLoggerInterceptor(),
			grpcmw.LogErrUnaryMW(),
		),
		grpc.ChainStreamInterceptor(
			observability.StreamTraceContextLoggerInterceptor(),
			grpcmw.LogErrStreamMW(),
		),
	}
}
