FROM golang:1.27 AS build-stage

WORKDIR /app

# 계약 모듈은 go.work로 해석된다 — 발행 go.mod에 replace를 두지 않으므로,
# 서버 빌드는 워크스페이스가 있어야 계약 모듈을 소스로 찾는다.
COPY go.mod go.sum go.work ./
COPY ./api/ ./api/
RUN go mod download

COPY ./careerhub/posting_service/ ./careerhub/posting_service/
COPY ./internal/migration/ ./internal/migration/
RUN ls --recursive ./

RUN CGO_ENABLED=0 GOOS=linux go build -o myapp ./careerhub/posting_service/

# Deploy the application binary into a lean image
FROM gcr.io/distroless/base-debian11 AS build-release-stage

WORKDIR /

COPY --from=build-stage /app/myapp /myapp

USER nonroot:nonroot

CMD ["/myapp"]
