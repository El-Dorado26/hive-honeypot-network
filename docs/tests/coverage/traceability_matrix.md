cd ~/hive-honeypot-network

cat > docs/tests/coverage/traceability_matrix.md <<'EOF'
# HIVE Software Test Traceability Matrix

## 1. Purpose and Source

This matrix maps the official HIVE Requirements Specification, version
1.2, to the implemented functionality and available verification evidence.

The specification defines eight mandatory functional requirements
(FR-01 to FR-08), eight user stories (US-01 to US-08), and ten mandatory
non-functional requirements (NFR-01 to NFR-10).



## 2. Functional Requirements Traceability

| Requirement | User Story | Verification Evidence | Current Status |
|---|---|---|---|
| FR-01: User Authentication | US-01 | Registration, login, password hashing, JWT generation and validation tests in `internal/auth/`. | Automated tests passed |
| FR-02: Role-Based Authorization | US-02 | Authentication middleware and role authorization tests in `internal/auth/middleware_test.go`. | Automated tests passed |
| FR-03: Honeypot Management | US-03 | No dedicated automated tests for registering, updating and managing honeypot sources were identified. | Not verified |
| FR-04: Event Ingestion | US-04 | Event handler tests in `internal/events/handler_test.go`; manual end-to-end tests of SSH, HTTP and API honeypot event delivery. | Partially verified |
| FR-05: Event Normalization and Storage | US-05 | Event validation and handler-level storage interaction tests. Direct database event-store methods have 0% measured Go statement coverage. | Partially verified |
| FR-06: Detection Rules and Alerts | US-06 | Detection engine tests and alert handler tests in `internal/detection/` and `internal/alerts/`. Manual verification confirmed alert creation and status updates. | Automated and manual tests passed for implemented behavior |
| FR-07: Dashboard and Event Search | US-07 | Backend event listing, pagination and alert API tests. React dashboard behavior and frontend states have not been verified here. | Partially verified |
| FR-08: Audit Logging | US-08 | An audit-log database table exists, but dedicated automated tests for audit completeness, outcomes, secret exclusion and access control were not identified. | Not verified |

## 3. Automated Test Inventory

The following Go test files are present:

| Component | Test File |
|---|---|
| API health | `cmd/api/main_test.go` |
| Alert management | `internal/alerts/handler_test.go` |
| Authentication | `internal/auth/login_test.go` |
| Authorization | `internal/auth/middleware_test.go` |
| Password handling | `internal/auth/password_test.go` |
| Registration | `internal/auth/registration_test.go` |
| Token handling | `internal/auth/token_test.go` |
| User database operations | `internal/database/users_test.go` |
| Detection engine | `internal/detection/engine_test.go` |
| Event handling | `internal/events/handler_test.go` |

The current test inventory contains 44 Go test functions.

## 4. Non-Functional Requirements Traceability

| Requirement | Verification Evidence Available | Current Status |
|---|---|---|
| NFR-01: Authentication and authorization responses | Middleware tests cover missing, invalid and valid tokens and role permissions. | Partially verified |
| NFR-02: Input validation and error handling | Event-handler tests cover invalid requests and oversized requests. | Partially verified |
| NFR-03: Event-ingestion response time | A 100-request benchmark with recorded per-request timings and p95 result has not yet been documented. | Not verified |
| NFR-04: Recovery after invalid requests | Handler-level invalid-request tests exist. The full 100-invalid-request recovery procedure has not yet been recorded. | Partially verified |
| NFR-05: Audit completeness and sensitive-data exclusion | Honeypot event sanitization was manually tested, but audit completeness and audit-log secret exclusion have not been verified. | Not verified |
| NFR-06: Backend access-control enforcement | Authentication middleware and role tests exist. Direct unauthorized administrative-operation tests are still needed. | Partially verified |
| NFR-07: Dashboard state handling | Frontend loading, empty-result and API-error states have not been verified. | Not verified |
| NFR-08: Common event schema | Event ingestion and honeypot integrations have been tested, but a complete schema-conformance test across integrations is still needed. | Partially verified |
| NFR-09: Automated test coverage of Must requirements | This traceability matrix and Go coverage report provide initial evidence. Several requirements still lack automated tests. | Partially verified |
| NFR-10: Reproducible development setup | Setup documentation exists, but a clean-environment reproduction test has not been recorded. | Not verified |

## 5. Go Statement Coverage

Coverage was measured with:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
