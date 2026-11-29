# HIVE Non-Functional Test Cases

**Project:** HIVE Honeypot Network  
**Version:** 1.1  
**Status:** Test plan with execution results

## 1. Test Environment

- Backend: Go
- Database: PostgreSQL
- Frontend: Not implemented
- Test data: Synthetic events and dedicated test accounts
- Execution environment: Local development environment (Linux Mint)
- API address: `http://localhost:8080`
- Automated test command: `go test ./...`
- Coverage command: `go test ./... -cover`

## 2. NFT-01: Authentication Enforcement

**Requirement:** NFR-01

**Objective:** Verify that protected API endpoints reject requests without valid authentication.

**Test procedure:**
1. Send a request to the events endpoint without an authentication token.
2. Send a request to the alerts endpoint without an authentication token.
3. Log in using valid credentials.
4. Send a request to the events endpoint using the returned JWT token.

**Expected results:**
- Requests without valid authentication receive HTTP 401.
- Valid authentication allows access subject to role authorization.
- Responses do not expose passwords or authentication secrets.

**Execution result:**
- `GET /api/v1/events` without a token: HTTP 401.
- `GET /api/v1/alerts` without a token: HTTP 401.
- Login with valid credentials: Successful.
- `GET /api/v1/events` with a valid JWT: HTTP 200.

**Status:** Passed for the tested endpoints.

## 3. NFT-02: Malformed Event Handling

**Requirement:** NFR-02

**Objective:** Verify that invalid event submissions are rejected safely and that valid events can still be processed afterward.

**Test procedure:**
1. Submit malformed JSON.
2. Submit an event with a missing required field.
3. Submit an event with an empty source.
4. Submit an event with an invalid `event_data` type.
5. Submit a request with an unsupported Content-Type.
6. Submit a valid event after the invalid submissions.

**Expected results:**
- Invalid submissions receive appropriate HTTP 4xx responses.
- Invalid events are rejected.
- The backend remains operational.
- Valid events can still be processed.

**Execution result:**
- Malformed JSON: HTTP 400.
- Missing `occurred_at`: HTTP 400.
- Empty `source`: HTTP 400.
- Invalid `event_data` type: HTTP 400.
- Unsupported Content-Type (`text/plain`): HTTP 415.
- Valid event after invalid submissions: HTTP 201.
- Created event ID: 113.

**Status:** Passed for the tested validation cases.

## 4. NFT-03: Event Ingestion Performance

**Requirement:** NFR-03

**Objective:** Measure event ingestion response time under a controlled workload.

**Test procedure:**
1. Prepare 100 valid synthetic event submissions.
2. Submit them to the actual HIVE event ingestion API.
3. Record each request's response time.
4. Calculate the 95th-percentile response time.
5. Record failed requests and the test environment.

**Acceptance criteria:**
- At least 95 of the 100 requests complete within 500 ms.
- The report includes the workload, environment, p95 response time, and failure count.
- Database persistence is included in the measurement.

**Execution result:**
- Total requests: 100.
- Successful responses (HTTP 201): 100.
- Failed requests: 0.
- Average response time: 1.64 ms.
- 95th-percentile response time (p95): 2.29 ms.
- Maximum response time: 6.15 ms.
- Requests completed under 500 ms: 100/100.
- The test used the actual API and local PostgreSQL database. Event insertion and detection evaluation were included.

**Status:** Passed.

## 5. NFT-04: Recovery After Invalid Input

**Requirement:** NFR-04

**Objective:** Verify that the backend continues operating after repeated malformed submissions.

**Test procedure:**
1. Submit 100 malformed event requests.
2. Verify that each invalid request is rejected.
3. Submit a valid event without restarting the API.
4. Verify that the valid event is accepted.

**Acceptance criteria:**
- The backend remains operational.
- All invalid requests are rejected.
- The final valid event is successfully processed.

**Execution result:**
- Invalid requests sent: 100.
- Invalid requests rejected: 100 (HTTP 400).
- API restart required: No.
- Valid request after invalid requests: HTTP 201.
- Created event ID: 112.

**Status:** Passed.

## 6. NFT-05: Audit Completeness and Secret Protection

**Requirement:** NFR-05

**Objective:** Verify that security-relevant administrative actions are audited without exposing secrets.

**Test procedure:**
1. Inspect the audit-log database schema.
2. Search the Go application for audit logging implementation.
3. Check whether application actions generate audit records.
4. Inspect the available audit fields and secret-handling restrictions.

**Acceptance criteria:**
- Required administrative actions have corresponding audit records.
- Required audit fields are present.
- Passwords and authentication secrets are not recorded.

**Execution result:**
- An `audit_logs` table exists in `migrations/Initial_schema.sql`.
- The table contains `user_id`, `action`, `outcome`, `details`, and `created_at`.
- No application-level audit logging implementation was found in the Go source files.
- The `details` JSONB field accepts arbitrary JSON objects; secret exclusion has not been verified.
- Audit completeness has not been verified.

**Status:** Not verified.

## 7. NFT-06: Authorization Enforcement

**Requirement:** NFR-06

**Objective:** Verify that users without the required permissions cannot access protected operations.

**Test procedure:**
1. Test access to protected endpoints without authentication.
2. Test access using an authorized account.
3. Execute the automated role authorization tests.
4. Check whether users with insufficient roles are denied access.

**Expected results:**
- Unauthorized operations are denied.
- Authorized operations succeed when other requirements are satisfied.
- Authorization is enforced by the backend.

**Execution result:**
- `GET /api/v1/alerts` without a token: HTTP 401.
- `GET /api/v1/alerts` with an authorized account: HTTP 200.
- ADMIN accessing an ADMIN route: HTTP 200 (automated test).
- ANALYST accessing an ANALYST route: HTTP 200 (automated test).
- ANALYST accessing an ADMIN route: HTTP 403 (automated test).
- Command: `go test -v ./internal/auth -run TestRequireRole`.
- All three test cases passed.

**Limitation:** Role restrictions were tested through the authorization middleware. A live request using a lower-privilege account was not performed.

**Status:** Partially verified.

## 8. NFT-07: Dashboard Usability States

**Requirement:** NFR-07

**Objective:** Verify that the dashboard communicates its loading and data-retrieval states.

**Test procedure:**
1. Delay the dashboard API response.
2. Return an empty event list.
3. Simulate an API error.
4. Return valid event data.

**Acceptance criteria:**
- A loading indicator is displayed during requests.
- An empty-state message appears when no events exist.
- A clear error message appears when data retrieval fails.
- Valid event data is displayed correctly.

**Execution result:**
- The frontend has not been implemented.
- Dashboard behavior could not be tested.

**Status:** Not verified.

## 9. NFT-08: Common Event Schema Conformance

**Requirement:** NFR-08

**Objective:** Verify that supported honeypot integrations produce events following the common HIVE event schema.

**Test procedure:**
1. Inspect the event-building functions of each implemented honeypot.
2. Compare their output structures.
3. Check required fields and timestamp handling.
4. Review existing manual integration test evidence.

**Acceptance criteria:**
- Required fields are present.
- Field types follow the documented schema.
- Invalid events are rejected or handled according to the API contract.

**Execution result:**
- HTTP honeypot: Uses the common four-field event structure.
- SSH honeypot: Uses the common four-field event structure.
- API honeypot: Uses the common four-field event structure.
- All three use `source`, `event_type`, `occurred_at`, and `event_data`.
- Timestamps are generated in UTC.
- Event-specific information is placed inside `event_data`.
- Manual integration testing of the three honeypots was previously performed.

**Limitation:** Formal automated schema-conformance tests have not been implemented.

**Status:** Partially verified.

## 10. NFT-09: Automated Test Coverage

**Requirement:** NFR-09

**Objective:** Verify that implemented mandatory functional requirements have corresponding automated tests.

**Test procedure:**
1. Review the functional requirements traceability matrix.
2. Identify implemented mandatory functional requirements.
3. Review the available automated tests.
4. Execute the Go test suite.
5. Review the statement coverage report.

**Acceptance criteria:**
- Implemented mandatory requirements have corresponding automated tests.
- All automated tests execute successfully.
- Unimplemented requirements are clearly identified as pending.
- Test coverage results are documented.

**Execution result:**
- Go packages tested: 6.
- All package tests: Passed.
- Test functions: 44 across 10 test files.
- Overall statement coverage: 50.8%.

Package coverage:

| Package | Coverage |
|---|---:|
| `cmd/api` | 13.5% |
| `internal/alerts` | 62.4% |
| `internal/auth` | 76.6% |
| `internal/database` | 0.0% |
| `internal/detection` | 81.4% |
| `internal/events` | 81.1% |

**Limitation:** The database package has 0.0% statement coverage, and not all implemented functional requirements have corresponding automated tests.

**Status:** Partially verified.

## 11. NFT-10: Reproducible Development Setup

**Requirement:** NFR-10

**Objective:** Verify that another team member can set up HIVE using the repository documentation.

**Test procedure:**
1. Review the documented setup instructions.
2. Configure the required environment variables and database.
3. Build and start the application.
4. Execute the documented test suite.

**Acceptance criteria:**
- Setup instructions are available.
- Required dependencies and configuration are documented.
- The application can be built and started.
- The documented tests execute successfully.

**Execution result:**
- Setup instructions are available in `README.md`.
- The local HIVE API was successfully built and executed.
- PostgreSQL connectivity was verified using `/health/db`.
- The API health endpoint returned HTTP 200.
- The Go test suite passed.

**Limitation:** A separate clean-environment setup by another team member was not performed.

**Status:** Passed with qualification.

## 12. Test Reporting

The following information is documented for each executed test:

- Test ID and linked requirement.
- Execution date and environment.
- Actual result and measured values.
- Pass, fail, partially verified, or not verified status.
- Relevant test evidence and any identified limitations.
