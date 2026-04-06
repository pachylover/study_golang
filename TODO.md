# Go 학습 TODO 리스트

아래는 **초급 → 중급 → 실전** 순서로 정리한 학습 로드맵입니다.
체크박스를 하나씩 완료해보세요.

---

## 0) 환경 세팅

- [x] Go 설치 및 `go version` 확인
- [x] 에디터(예: VS Code) + Go 확장 설치
- [x] `sandbox/hello`에서 `go mod init` 후 Hello World 실행
- [x] `go fmt`, `go test`, `go run` 기본 명령 익히기

## 1) Go 기초 문법

- [x] 변수/상수, 기본 타입, 타입 변환
- [x] 조건문/반복문/스위치
- [ ] 함수(다중 반환값, 가변 인자, defer)
- [ ] 포인터 기초 (`*`, `&`)
- [ ] 배열/슬라이스 차이와 append 동작 원리
- [ ] 맵(map) 사용 패턴

## 2) 구조화와 설계

- [ ] struct 선언/초기화/메서드
- [ ] 인터페이스 기본과 암시적 구현
- [ ] 에러 처리 패턴 (`errors.New`, `fmt.Errorf`, wrapping)
- [ ] 패키지 분리와 파일 구성 규칙
- [ ] `notes/`에 "좋은 Go 코드 규칙 10개" 정리

## 3) 실습 문제 (exercises)

- [ ] 문자열 뒤집기 함수 작성 + 테스트
- [ ] 중복 문자 카운트 함수 작성 + 테스트
- [ ] 슬라이스에서 최댓값/최솟값 함수 작성 + 테스트
- [ ] 간단한 스택/큐 구현
- [ ] JSON 파싱 연습 (struct 태그 활용)

## 4) 동시성 핵심

- [ ] goroutine 생성과 실행 흐름 이해
- [ ] channel 송수신, 버퍼 채널 비교
- [ ] `select` 기본 사용
- [ ] `sync.WaitGroup`으로 작업 동기화
- [ ] race condition 개념 + `go test -race` 체험

## 5) 표준 라이브러리 익히기

- [ ] `strings`, `strconv`, `time` 핵심 함수
- [ ] `os`, `io`, `bufio`로 파일 읽기/쓰기
- [ ] `net/http`로 간단 서버 만들기
- [ ] `encoding/json`으로 API 응답 처리
- [ ] `context`를 사용해 timeout 제어

## 6) 미니 프로젝트 (projects)

- [ ] CLI TODO 앱 (파일 저장형)
- [ ] 간단 REST API 서버 (메모리 저장소)
- [ ] Worker Pool 예제 (동시 작업 처리)
- [ ] 로그 수집/집계 툴 (파일 입력 → 요약 출력)

## 7) 테스트/품질

- [ ] 테이블 기반 테스트 작성법 익히기
- [ ] 경계값 테스트 3개 이상 작성
- [ ] 벤치마크 테스트(`go test -bench .`) 1개 작성
- [ ] 리팩터링 전/후 테스트로 회귀 확인

## 8) 심화(선택)

- [ ] 제네릭(generics) 기본 패턴
- [ ] 인터페이스 설계 원칙(SOLID 중 ISP 관점)
- [ ] 메모리/escape analysis 개념 학습
- [ ] pprof로 간단 성능 측정

---

## 주간 운영 루틴 (추천)

- [ ] 주 3회 이상, 1회 60~90분 학습
- [ ] 매 세션마다 `개념 1개 + 실습 1개` 완료
- [ ] 주말에 미완료 항목 정리 + 다음 주 3개 목표 재설정

## 완료 기준

- [ ] exercises 10개 이상 + tests 포함
- [ ] mini projects 2개 이상 완성
- [ ] README와 notes만 보고도 본인이 다시 구현 가능
