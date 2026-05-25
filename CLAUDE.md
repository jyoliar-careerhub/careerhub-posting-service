# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 프로젝트 개요

CareerHub Posting Service — 채용공고 데이터를 관리하는 Go 마이크로서비스. MongoDB를 저장소로 사용하며, 4개의 gRPC 서버를 동시에 실행한다.

## 빌드 및 실행 명령어

```bash
make build          # 바이너리 빌드 (./myapp)
make run            # 빌드 후 실행 (test.env 환경변수 사용)
make test           # 전체 테스트 실행 (./test/... 대상, -p 1 직렬 실행)
make proto          # .proto 파일로부터 Go 코드 생성
make image_build    # Docker 이미지 빌드
```

단일 테스트 실행:
```bash
env $(cat test.env | xargs) go test -timeout 60s ./test/경로/...
```

별도의 로컬 MongoDB 기동은 필요하지 않다. `test/tinit/` 패키지가 testcontainers-go로 MongoDB 컨테이너를 자동 기동(동적 포트, 세션당 1개)하며, 매 테스트 시작 시 schemamigrate 마이그레이션 + `db.Drop()`으로 초기화한다. `MONGO_URI` 환경변수가 설정되어 있으면 컨테이너 대신 그 인스턴스를 사용한다. 사전 요건은 Docker가 동작 가능한 환경뿐이다.

## 아키텍처

### 진입점 및 서비스 구조

`careerhub/posting_service/main.go` → `app/app.go`에서 4개의 gRPC 서버를 고루틴으로 동시 실행:

| 서비스 | 패키지 | 기본 포트 | 역할 |
|--------|--------|-----------|------|
| Provider | `provider_grpc/` | 50051 | 채용공고/회사/스킬/카테고리 등록 및 관리 |
| Scanner | `scanner_grpc/` | 50052 | 미완료 공고 조회, 스킬 스캔 결과 저장 |
| REST API | `rest_api/` | 50053 | 클라이언트용 검색/필터 쿼리 |
| Suggester | `suggester/` | 50054 | 시간 범위 기반 공고 추천 |

### 각 gRPC 서비스 내부 구조

각 서비스는 동일한 레이어 패턴을 따른다:
- `*_grpc/` 또는 최상위: gRPC 서버 초기화 및 proto 정의
- `gServer/` 또는 `*_server/`: gRPC 핸들러 구현
- `rpcService/` 또는 비즈니스 로직 레이어: 서비스 로직
- `rpcRepo/` 또는 `repo/`, `apirepo/`: MongoDB 데이터 접근

### 공통 모듈 (`common/`)

- `vars/` — 환경변수 로딩 (`MONGO_URI`, `DB_NAME`, 각 gRPC 포트, 인증 정보)
- `mongocfg/` — MongoDB 연결 및 컬렉션 초기화. 시작 시 `CheckIndexViaCollection`으로 인덱스 정합성 검증
- `domain/` — 도메인 모델 (각 하위 패키지: `jobposting`, `company`, `skill`, `category`, `site`). 모든 모델은 `MongoDBModel` 인터페이스 구현 (`Collection()`, `IndexModels()`)

### 주요 도메인 모델

- **JobPostingInfo**: 핵심 엔티티. `JobPostingId(site+postingId)`로 유니크 식별. 상태값은 `HIRING`/`CLOSED`. `RequiredSkill`에 스킬 출처(`SkillFrom`) 추적
- **Skill/SkillName**: 기술 스택 매핑 및 이름 변형 관리

## 핵심 패턴

- **에러 처리**: `terr.Wrap(err)`로 에러 컨텍스트 추가 (goutils 패키지)
- **미들웨어**: TraceID 전파 + 에러 로깅 (Unary/Stream 양쪽 적용, `utils/mwutils.go`)
- **MongoDB Upsert 패턴**: 채용공고 등록 시 insert-or-update 방식
- **인덱스 검증**: 앱 시작 시 도메인 모델이 정의한 인덱스와 실제 DB 인덱스 정합성 확인

## 환경변수

`test.env` 참조. 선택적 인증 변수: `MONGO_AUTH_MECHANISM`, `MONGO_AUTH_SOURCE`, `DB_USERNAME`, `DB_PASSWORD`.

## 테스트

- `test/` 디렉토리에 통합 테스트 위치
- `test/tinit/`: 테스트용 앱 초기화 헬퍼 (`RunTestApp(t)`)
- `test/testutils/`: 도메인 객체 팩토리
- testify 프레임워크 사용 (assert, require)
- 테스트마다 DB 리셋 후 gRPC 클라이언트로 검증


## 문서 파일명 규칙

`docs/` 디렉토리의 문서 파일명은 `YYMMDDHHmm_제목.md` 형식으로 작성합니다. prefix는 문서 최초 생성 시각(KST)을 나타내며, 이를 통해 파일명 정렬만으로 생성 시간순 정렬이 가능합니다.

```
예시: 2603251254_refactoring-plan.md  (2026년 3월 25일 12시 54분 생성)
```

## 문서 작성 포맷

`docs/` 디렉토리에 계획서·분석서 등 문서를 작성할 때 아래 헤더를 반드시 포함합니다:

```markdown
# 문서 제목

**작성일**: YYYY-MM-DD HH:MM (KST)
**최종 수정일**: YYYY-MM-DD HH:MM (KST)
**대상 서비스**: 해당 문서가 다루는 서비스 목록 (쉼표 구분)

---
```

- 날짜와 시간은 한국 표준시(KST, UTC+9) 기준으로 기록합니다.
- 문서를 수정할 때마다 **최종 수정일**을 갱신합니다.
