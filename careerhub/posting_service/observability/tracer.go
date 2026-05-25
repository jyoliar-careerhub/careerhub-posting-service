// Package observability는 OTel SDK 초기화·shutdown 및 gRPC 서버용 trace context bridge를 담당한다.
//
// 트레이서 init + gRPC interceptor만 처리 (Phase 4-B). logs/metrics는 별도 Phase에서.
package observability

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// InitTracer는 글로벌 TracerProvider와 TextMapPropagator를 초기화한다.
//
// 설정은 환경변수로부터 읽는다 (manifest에서 주입):
//   - OTEL_EXPORTER_OTLP_ENDPOINT: Alloy(careerhub 텐넌트 전용)의 OTLP gRPC 엔드포인트
//   - OTEL_EXPORTER_OTLP_PROTOCOL: "grpc"
//   - OTEL_SERVICE_NAME: K8s Deployment label `app`
//   - OTEL_RESOURCE_ATTRIBUTES: `deployment.environment=<namespace>` 등 추가 속성
//
// X-Scope-OrgID 헤더는 본 함수에서 박지 않는다 — Alloy가 단일 텐넌트 하드코딩으로 박음.
//
// 샘플러는 ParentBased(TraceIDRatioBased(1.0)) — 초기 100% 샘플링. 상위(api-composer 등)에서
// 샘플링이 결정되었으면 그것을 따르고, 새 root span은 100% 샘플링.
//
// 반환값:
//   - shutdown: graceful shutdown 함수. main에서 defer로 호출하여 batched span flush
//   - err: 초기화 실패 시 (exporter 생성 실패 등)
func InitTracer(ctx context.Context) (shutdown func(context.Context) error, err error) {
	res, err := resource.New(ctx,
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
		resource.WithProcess(),
		resource.WithContainer(),
	)
	if err != nil {
		return nil, fmt.Errorf("observability: resource init failed: %w", err)
	}

	exporter, err := otlptracegrpc.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("observability: otlp exporter init failed: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(1.0))),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return tp.Shutdown, nil
}
