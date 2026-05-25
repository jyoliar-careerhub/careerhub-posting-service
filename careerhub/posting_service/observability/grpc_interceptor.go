package observability

import (
	"context"

	"github.com/jae2274/goutils/mw"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
)

// SpanIDCtxKey는 ctx에 span_id를 박을 때 사용하는 키.
// goutils가 trace_id ctx key를 mw.CtxKeyTraceID("trace_id")로 정의하고 있으므로
// span_id도 동일하게 string literal 키로 둔다 (llog.SetDefaultContextData가 string key 기반).
const SpanIDCtxKey = "span_id"

// UnaryTraceContextLoggerInterceptor는 OTel span context의 TraceID/SpanID를
// goutils llog가 자동 추출하도록 ctx에 string 키로 박는 gRPC unary server interceptor.
//
// 전제: otelgrpc.NewServerHandler() StatsHandler 다음에 체인되어야 한다.
// otelgrpc가 incoming `traceparent` metadata에서 span을 ctx에 주입한 뒤,
// 본 interceptor가 그 span에서 TraceID/SpanID hex 문자열을 추출하여
// goutils 컨벤션의 ctx 키(`trace_id`, `span_id`)에 박는다.
//
// 결정 ② (Phase 4-B 사전 조사 §2.5): goutils trace_id를 OTel TraceID로 교체.
// 기존 grpcmw.GetTraceIdUnaryMW가 발급하던 UUID v4는 더 이상 사용하지 않는다.
//
// span context가 invalid한 경우는 ctx를 그대로 통과시킨다.
func UnaryTraceContextLoggerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		sc := trace.SpanFromContext(ctx).SpanContext()
		if sc.IsValid() {
			ctx = context.WithValue(ctx, mw.CtxKeyTraceID, sc.TraceID().String())
			ctx = context.WithValue(ctx, SpanIDCtxKey, sc.SpanID().String())
		}
		return handler(ctx, req)
	}
}

// StreamTraceContextLoggerInterceptor는 Unary용의 stream 대응판.
//
// gRPC ServerStream의 ctx는 외부 변경이 불가능하므로 wrappedServerStream으로 감싸서
// 갱신된 ctx를 가진 stream을 downstream handler에 전달한다.
func StreamTraceContextLoggerInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx := ss.Context()
		sc := trace.SpanFromContext(ctx).SpanContext()
		if sc.IsValid() {
			ctx = context.WithValue(ctx, mw.CtxKeyTraceID, sc.TraceID().String())
			ctx = context.WithValue(ctx, SpanIDCtxKey, sc.SpanID().String())
			ss = &wrappedServerStream{ServerStream: ss, ctx: ctx}
		}
		return handler(srv, ss)
	}
}

type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedServerStream) Context() context.Context {
	return w.ctx
}
