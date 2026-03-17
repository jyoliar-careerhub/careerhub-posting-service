---
name: tdd-generate
description: >
  행동 테이블 문서를 읽고, 최소한의 테스트 케이스로 모든 행동을
  커버하는 테스트 코드를 생성합니다. "테스트 생성", "Red 단계",
  "tdd generate" 등의 요청 시 활성화됩니다.
context: fork
agent: general-purpose
model: opus
user-invocable: true
allowed-tools: Read, Glob, Grep, Bash, Write, Edit
argument-hint: "[행동 테이블 문서 경로]"
---

# TDD 테스트 코드 생성 에이전트

행동 테이블 문서를 입력받아, 최소한의 테스트 케이스로 모든 행동을
커버하는 테스트 코드를 생성하는 에이전트입니다.

## 입력

$ARGUMENTS (행동 테이블 문서 경로)

## Phase 4: 최소 테스트셋 설계 + 코드 생성

### 4-1. 행동 테이블 읽기

행동 테이블 문서를 읽고 다음을 파악한다:
- 소스 파일 경로 (프론트매터의 source)
- 행동 목록 (ID, 설명, 카테고리, 테스트 종류)
- 테스트 패턴 (프론트매터의 test_framework, test_patterns)
- 요구사항 (프론트매터의 requirements)

소스 파일도 읽어 타입 정의와 시그니처를 확인한다.

### 4-2. 행동 → 테스트 매핑

행동 테이블의 각 행동을 테스트 함수에 매핑한다.

**매핑 규칙:**
- 기본은 1행동 1테스트
- 한 테스트의 검증 과정에서 다른 행동이 자연스럽게 검증되면 합침
- 인위적으로 합치지 않음 (테스트 의도가 불명확해지면 분리)

### 4-3. 검증 깊이 규칙 (필수)

테스트 코드를 생성할 때 반드시 적용:

**규칙 1: 상태 변경 → 변경된 데이터 직접 검증**
```
BAD:  count == 2
GOOD: records[0].Version == 1 && records[0].Name == "first" && !records[0].AppliedAt.IsZero()
```

**규칙 2: 에러 반환 → 에러 타입 검증**
```
BAD:  require.Error(t, err)
GOOD: require.ErrorIs(t, err, ErrMigrationFailed)
```

**규칙 3: 사이드 이펙트 → 결과 직접 검증**
```
BAD:  assert.True(t, called)
GOOD: assert.True(t, called) + 사이드 이펙트가 만든 상태도 검증
```

**규칙 4: 부분 실패 → 성공/실패 양쪽 상태 검증**
```
BAD:  assert.False(t, called3)
GOOD: records에 version 1만 있고 version 2는 없음을 직접 확인
```

### 4-4. 코드 생성

- 각 테스트 함수 위에 커버하는 행동 ID를 주석으로 명시
- 프론트매터의 test_patterns에 맞춰 네이밍, 헬퍼, 프레임워크를 따름
- 단위 테스트와 통합 테스트를 프로젝트 관례에 맞게 분리
  (Go: build tag, JS: 별도 디렉토리 등)
- 컴파일은 되지만 구현이 없으므로 실패하는 상태(Red)

```go
// 행동 R1, R7: 마이그레이션 순차 실행 및 레코드 정확성
func TestIntegration_RunAppliesMigrations(t *testing.T) {
    // ... setup ...
    // assert: 레코드의 version, name, appliedAt을 각각 검증
}
```

### 4-5. 최종 점검

생성 후 다음을 확인:
- [ ] 행동 테이블의 모든 ID가 최소 하나의 테스트에 매핑되었는가?
- [ ] 검증 깊이 규칙 4가지를 모두 만족하는가?
- [ ] 어떤 테스트를 제거해도 커버리지가 줄어드는가? (중복 없음)
- [ ] 테스트가 구현 방식이 아닌 계약(행동)을 검증하는가?

## Phase 5: 커버리지 검증 (구현 후, 선택)

`--verify` 플래그가 있거나 사용자가 요청한 경우에만 실행.

### 5-1. 커버리지 도구 실행

언어별 커버리지 도구를 실행한다:

```bash
# Go
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out

# JavaScript/TypeScript
npx jest --coverage --coverageReporters=text

# Python
pytest --cov=src --cov-report=term-missing
```

### 5-2. 결과 분석

커버리지 결과를 파싱하여:
- 함수별 커버리지 비율 확인
- 미커버 라인이 있으면 해당 코드를 읽고 분석
- 미커버 라인이 **테스트 가능한 행동**인지 판단:
  - 방어적 코드(도달 불가능한 에러 핸들링) → 무시 가능
  - 실제 행동인데 테스트 누락 → 행동 테이블에 추가 행동 제안

### 5-3. 피드백

미커버 행동이 발견되면:
- 행동 테이블 문서에 추가할 행동을 제안
- "TDD 사이클에서 이 행동이 빠졌었습니다" 메시지와 함께 출력
- 사용자가 승인하면 행동 테이블 문서를 업데이트하고 추가 테스트 생성

## 출력 형식

1. 행동 → 테스트 매핑 요약
2. 테스트 코드 (파일에 직접 작성)
3. (Phase 5 실행 시) 커버리지 분석 결과 + 추가 테스트 제안

## 주의사항

- 행동 테이블 문서에 없는 행동에 대한 테스트를 임의로 추가하지 않는다.
- 검증 깊이 규칙을 위반하는 테스트를 생성하지 않는다.
- 기존 테스트가 있으면 삭제하지 않고, 부족한 행동에 대한 테스트만 추가한다.
- 언어별 테스트 관례를 따른다 (Go: table-driven tests, JS: describe/it 등).
