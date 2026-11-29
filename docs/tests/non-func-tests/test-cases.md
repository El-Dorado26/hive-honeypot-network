# HIVE Non-Functional Test Cases

**Project:** HIVE Honeypot Network  
**Version:** 1.0  
**Status:** Test plan with partial execution evidence

## 1. Test Environment

- Backend: Go
- Database: PostgreSQL
- Frontend: React
- Test data: Synthetic events and dedicated test accounts
- Execution environment: Local development environment
- Automated test command: `go test ./...`
- Coverage command: `go test ./... -coverprofile=coverage.out`


## 2. NFT-01: Authentication Enforcement

**Requirement:** NFR-01

**Objective:** Verify that protected API endpoints reject requests without valid authentication.

**Test procedure:**
1. Send a request without an authentication token.
2. Send a request with an invalid token.
3. Send a request with a valid token.

**Expected results:**
- Requests without valid authentication receive HTTP 401.
- Valid authentication allows access subject to role authorization.
- Responses do not expose passwords or authentication secrets.

**Available evidence:** Authentication middleware tests in `internal/auth/middleware_test.go`.

**Status:** Partially verified.

## 3. NFT-02: Malformed Event Handling

**Requirement:** NFR-02

**Objective:** Verify that invalid event submissions are rejected safely.

**Test procedure:**
1. Submit malformed JSON.
2. Submit an event with missing required fields.
3. Submit an event with invalid field values.
4. Submit a valid event after invalid submissions.

**Expected results:**
- Invalid submissions receive appropriate HTTP 4xx responses.
- Invalid events are not stored as valid events.
- The backend remains operational.
- Valid events can still be processed.

**Available evidence:** Event handler tests in `internal/events/handler_test.go`.

**Execution result:**
- Total requests: 100
- Successful responses (HTTP 201): 100
- Failed requests: 0
- Average response time: 1.64 ms
- 95th-percentile response time (p95): 2.29 ms
- Maximum response time: 6.15 ms
- Requests completed under 500 ms: 100/100

**Status:** Passed.

## 4. NFT-03: Event Ingestion Performance

**Requirement:** NFR-03

**Objective:** Measure the response time of event ingestion under a controlled workload.

**Test procedure:**
1. Prepare 100 valid synthetic event submissions.
2. Submit them to the actual HIVE event ingestion API.
3. Record each request's response time.
4. Calculate the 95th-percentile response time.
5. Record failed requests and the test environment.

**Acceptance criteria:**
- At least 95 of the 100 requests complete within 500 ms.
- The report includes the workload, environment, p95 response time, and failure count.
- Database persistence must be included if required by the final performance measurement.

**Status:** Not verified against the complete API and database.

## 5. NFT-04: Recovery After Invalid Input

**Requirement:** NFR-04

**Objective:** Verify that the backend continues operating after repeated malformed submissions.

**Test procedure:**
1. Submit 100 malformed event requests.
2. Verify that each invalid request is rejected.
3. Submit a valid event.
4. Verify that the valid event is accepted and persisted.

**Acceptance criteria:**
- The backend remains operational.
- The final valid event is successfully processed and persisted.
- Invalid events are not stored as valid events.

**Available evidence:** Individual invalid-request handler tests exist. The complete 100-request recovery procedure against the current backend remains to be executed.

**Status:** Partially verified.

## 6. NFT-05: Audit Completeness and Secret Protection

**Requirement:** NFR-05

**Objective:** Verify that security-relevant administrative actions are audited without exposing secrets.

**Test procedure:**
1. Perform a supported administrative action.
2. Inspect the corresponding audit record.
3. Verify actor, action, timestamp, and outcome.
4. Inspect relevant logs for passwords, tokens, and other prohibited secrets.

**Acceptance criteria:**
- Required administrative actions have corresponding audit records.
- Required audit fields are present.
- Passwords and authentication secrets are not recorded.

**Available evidence:** An audit-log database table exists. Complete audit behavior has not been verified.

**Status:** Not verified.

## 7. NFT-06: Authorization Enforcement

**Requirement:** NFR-06

**Objective:** Verify that users without the required permissions cannot perform protected operations.

**Test procedure:**
1. Authenticate as a user without administrative permission.
2. Attempt a protected administrative operation directly through the API.
3. Repeat with an authorized account.

**Expected results:**
- Unauthorized operations are denied.
- Authorized operations succeed when other requirements are satisfied.
- Authorization is enforced by the backend.

**Available evidence:** Authentication middleware and role authorization tests in `internal/auth/middleware_test.go`.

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

**Status:** Not verified. Frontend behavior requires testing.

## 9. NFT-08: Common Event Schema Conformance

**Requirement:** NFR-08

**Objective:** Verify that supported honeypot integrations produce events conforming to the common HIVE event schema.

**Test procedure:**
1. Generate synthetic events from each implemented honeypot.
2. Submit them through the event ingestion API.
3. Inspect the resulting stored events.
4. Compare their fields and types against the documented schema.

**Acceptance criteria:**
- Required fields are present.
- Field types follow the documented schema.
- Invalid events are rejected or handled according to the API contract.

**Available evidence:** SSH, HTTP, and simulated API honeypot integrations have been manually tested. Formal automated schema-conformance tests remain outstanding.

**Status:** Partially verified.

## 10. NFT-09: Automated Test Coverage

**Requirement:** NFR-09

**Objective:** Verify that implemented mandatory functional requirements have corresponding automated tests.

**Test procedure:**
1. Review the functional requirements traceability matrix.
2. Identify implemented mandatory functional requirements.
3. Check that each implemented requirement has corresponding automated tests.
4. Execute the Go test suite using `go test ./...`.
5. Review the Go statement coverage report.

**Acceptance criteria:**
- Implemented mandatory requirements have corresponding automated tests.
- All automated tests execute successfully.
- Unimplemented requirements are clearly identified as pending.
- Test coverage results are documented.

**Available evidence:** The current Go test suite contains 44 test functions across six packages. Overall statement coverage is 50.8%.

**Status:** Partially verified.

## 11. NFT-10: Reproducible Development Setup

**Requirement:** NFR-10

**Objective:** Verify that another team member can set up HIVE using the repository documentation.

**Test procedure:**
1. Prepare a clean environment.
2. Follow the documented setup instructions.
3. Configure the required environment variables and database.
4. Build and start the application.
5. Execute the documented test suite.

**Acceptance criteria:**
- Setup completes without undocumented configuration steps.
- The application starts successfully.
- The documented tests execute successfully.

**Status:** Not verified.

## 12. Test Reporting

The following information is documented for each executed test:

- Test ID and linked requirement.
- Execution date and environment.
- Actual result and measured values.
- Pass, fail, partially verified, or not verified status.
- Relevant test evidence and any identified defects.
