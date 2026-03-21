FROM golang:1.25 AS build-stage

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY ./careerhub/posting_service/ ./careerhub/posting_service/
COPY ./cmd/migrator/ ./cmd/migrator/
COPY ./internal/migration/ ./internal/migration/
RUN ls --recursive ./

RUN CGO_ENABLED=0 GOOS=linux go build -o myapp ./careerhub/posting_service/
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o migrator ./cmd/migrator

# Deploy the application binary into a lean image
FROM gcr.io/distroless/base-debian11 AS build-release-stage

WORKDIR /

COPY --from=build-stage /app/myapp /myapp
COPY --from=build-stage /app/migrator /migrator

USER nonroot:nonroot

CMD ["/myapp"]
