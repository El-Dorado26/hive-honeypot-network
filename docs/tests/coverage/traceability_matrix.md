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
| NFR-01: Authentication and authorization responses | Automated middleware tests and live API checks. Unauthenticated event and alert requests returned HTTP 401; authenticated event retrieval returned HTTP 200. | Passed for tested endpoints |
| NFR-02: Input validation and error handling | Invalid JSON, missing timestamps, empty source values and invalid event-data types returned HTTP 400. Unsupported content types returned HTTP 415. A valid event was accepted afterward with HTTP 201. | Passed |
| NFR-03: Event-ingestion response time | A test of 100 valid event submissions resulted in 100 successful responses, zero failures, an average response time of 1.64 ms, a p95 response time of 2.29 ms and a maximum of 6.15 ms. All requests were below the 500 ms target. | Passed |
| NFR-04: Recovery after invalid requests | The API processed 100 malformed requests, returning HTTP 400 for all of them. The service remained operational, and a subsequent valid event submission returned HTTP 201 without restarting the API. | Passed |
| NFR-05: Audit completeness and sensitive-data exclusion | The `audit_logs` database table exists in the migration, but application-level audit logging, audit completeness and secret exclusion have not been fully implemented or verified. | Not verified |
| NFR-06: Backend access-control enforcement | Automated role-middleware tests confirmed that administrator and analyst permissions were accepted for their permitted roles, while an analyst attempting an administrator-only operation received HTTP 403. Live checks also confirmed HTTP 401 for missing authentication. Live testing with separate lower-privilege accounts remains outstanding. | Partially verified |
| NFR-07: Dashboard state handling | The React frontend has not been implemented. Loading, empty-result and API-error states therefore could not be tested. | Not verified |
| NFR-08: Common event schema | SSH, HTTP and simulated API honeypot implementations were inspected and manually tested for common event fields: `source`, `event_type`, `occurred_at` and `event_data`. Complete automated schema-conformance testing remains outstanding. | Partially verified |
| NFR-09: Automated test coverage of Must requirements | Go tests passed across six implemented packages. The coverage report records 50.8% overall statement coverage, with 44 test functions across 10 test files. Several requirements still lack automated tests. | Partially verified |
| NFR-10: Reproducible development setup | The README setup instructions were used to build and run the API. PostgreSQL connectivity was confirmed through `/health/db`, which returned HTTP 200. Go tests passed. Reproduction in a completely clean environment has not been independently tested. | Passed with qualification |

## 5. Go Statement Coverage

Coverage was measured with:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
