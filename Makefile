BINARY_NAME=myapp
CODE_DIR=./careerhub/posting_service
CONTAINER_IMAGE_NAME=careerhub-posting-service

# 계약 모듈 (jyoliar-lab/ops-workflow#31 · ADR-0020)
#   계약마다 자체 go.mod와 태그 네임스페이스를 갖는다 — 무관 계약의 변경이 다른
#   소비자에게 no-op 범프로 보이지 않게 하기 위함.
#   목록은 api/*/go.mod 에서 파생한다 — 계약을 추가할 때 고칠 목록이 없다.
#   (.github/workflows/contract-tag.yaml 도 같은 규칙으로 모듈을 찾는다)
CONTRACT_MODULES=$(patsubst %/go.mod,%,$(wildcard api/*/go.mod))

# 생성기는 provider 쪽에서 고정한다 — 소비자는 재생성하지 않는다.
#   플러그인 버전은 go.mod의 tool 지시어가, protoc 버전은 아래 PROTOC_VERSION이 정한다.
#   두 버전 모두 생성물 헤더에 박히므로, 로컬과 CI가 같은 버전을 써야 신선도 게이트
#   (.github/workflows/go-test.yaml)가 성립한다.
MODULE=github.com/jyoliar-careerhub/careerhub-posting-service
PROTOC_VERSION=35.1
TOOLS_DIR=$(CURDIR)/.tools
PROTOC=$(TOOLS_DIR)/protoc-$(PROTOC_VERSION)/bin/protoc
PROTOC_OS=$(shell uname -s | sed 's/Darwin/osx/; s/Linux/linux/')
PROTOC_ARCH=$(shell uname -m | sed 's/arm64/aarch_64/; s/aarch64/aarch_64/')

include test.env

## build: Build binary
build:
	@echo "Building..."
	@go build -ldflags="-s -w" -o ${BINARY_NAME} ${CODE_DIR}
	@echo "Built!"

image_build:
	@echo "Building..."
	@docker build -t ${CONTAINER_IMAGE_NAME}:latest .
	@echo "Built!"

## run: builds and runs the application
run: build
	@echo "Starting..."
	@env PROVIDER_GRPC_PORT=${PROVIDER_GRPC_PORT} SCANNER_GRPC_PORT=${SCANNER_GRPC_PORT} RESTAPI_GRPC_PORT=${RESTAPI_GRPC_PORT} MONGO_URI=${MONGO_URI} DB_NAME=${DB_NAME} DB_USERNAME=${DB_USERNAME} DB_PASSWORD=${DB_PASSWORD} SUGGESTER_GRPC_PORT=${SUGGESTER_GRPC_PORT} ./${BINARY_NAME}
	@echo "Started!"

## clean: runs go clean and deletes binaries
clean:
	@echo "Cleaning..."
	@go clean
	@rm ${BINARY_NAME}
	@echo "Cleaned!"

## start: an alias to run
start: run

## stop: stops the running application
stop:
	@echo "Stopping..."
	@-pkill -SIGTERM -f "./${BINARY_NAME}"
	@echo "Stopped!"

## restart: stops and starts the application
restart: stop start

$(PROTOC):
	@echo "Fetching protoc v$(PROTOC_VERSION) ($(PROTOC_OS)-$(PROTOC_ARCH))..."
	@mkdir -p $(TOOLS_DIR)
	@curl -sSfLo $(TOOLS_DIR)/protoc.zip https://github.com/protocolbuffers/protobuf/releases/download/v$(PROTOC_VERSION)/protoc-$(PROTOC_VERSION)-$(PROTOC_OS)-$(PROTOC_ARCH).zip
	@unzip -qo $(TOOLS_DIR)/protoc.zip -d $(TOOLS_DIR)/protoc-$(PROTOC_VERSION)
	@rm $(TOOLS_DIR)/protoc.zip

.PHONY: tools
## tools: 고정 버전의 protoc와 생성 플러그인을 .tools/ 에 준비한다
tools: $(PROTOC)
	@go build -o $(TOOLS_DIR)/bin/protoc-gen-go      google.golang.org/protobuf/cmd/protoc-gen-go
	@go build -o $(TOOLS_DIR)/bin/protoc-gen-go-grpc google.golang.org/grpc/cmd/protoc-gen-go-grpc

.PHONY: proto
## proto: 계약 모듈의 proto에서 Go 코드를 재생성한다 (결과는 commit 대상)
#   descriptor 경로는 proto package와 일치한다(proto_path = <모듈>/proto) — 소비자가
#   여러 provider 모듈을 함께 링크해도 protoregistry 파일 경로가 충돌하지 않는다.
proto: tools
	@for m in $(CONTRACT_MODULES); do \
		echo "Generating $$m..."; \
		PATH="$(TOOLS_DIR)/bin:$$PATH" $(PROTOC) \
			--proto_path=$$m/proto \
			--go_out=. --go_opt=module=$(MODULE) \
			--go-grpc_out=. --go-grpc_opt=module=$(MODULE) \
			$$(find $$m/proto -name '*.proto') || exit 1; \
	done

.PHONY: proto-suggester
## proto-suggester: 서버 트리에 남은 suggester 계약을 재생성한다 (계약 모듈 아님)
#   소비자(careerhub-suggester)가 이관 전 조직에 있어 모듈 분리 범위 밖이다 —
#   ops-workflow#31 은 restapi·provider·scanner 3계약만 다룬다.
proto-suggester: tools
	@PATH="$(TOOLS_DIR)/bin:$$PATH" $(PROTOC) \
		careerhub/posting_service/suggester/suggester_grpc/*.proto \
		--go_out=. --go-grpc_out=. --go-grpc_opt=paths=source_relative \
		--go_opt=paths=source_relative --proto_path=.

.PHONY: test
## test: runs all tests
test:
	@echo "Testing..."
	@env PROVIDER_GRPC_PORT=${PROVIDER_GRPC_PORT} SCANNER_GRPC_PORT=${SCANNER_GRPC_PORT} RESTAPI_GRPC_PORT=${RESTAPI_GRPC_PORT} DB_NAME=${DB_NAME} DB_USERNAME=${DB_USERNAME} DB_PASSWORD=${DB_PASSWORD} SUGGESTER_GRPC_PORT=${SUGGESTER_GRPC_PORT} go test -p 1 -timeout 60s ./test/...

