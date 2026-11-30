# HIVE Software Test Document

**Project:** HIVE: Honeypot Intelligence and Visibility Environment  
**Document:** Software Test Document  
**Version:** 1.0  
**Review date:** 30 November 2026  
**Testing branch:** `test_work`  
**Requirements Specification:** Version 1.2

---

## 1. Introduction

### 1.1 Purpose

This document describes the software testing activities performed for the HIVE (Honeypot Intelligence and Visibility Environment) project.

Its purpose is to explain the testing approach, identify the requirements covered by testing, present important test results, evaluate code coverage, document static analysis findings, and identify areas that require further implementation or verification.

The document provides an overview of the available testing evidence and its significance for the current state of the project.

### 1.2 Project Overview

HIVE is a honeypot-based security monitoring platform designed to collect and analyze suspicious activity.

The system is intended to include:

- A Go-based REST API.
- A PostgreSQL database for storing events and application data.
- SSH, HTTP and simulated API honeypots.
- Event validation, normalization and storage.
- Detection rules and alert management.
- Authentication and role-based access control.
- A React-based dashboard for displaying and searching collected events.

The current implementation includes backend functionality, database integration and honeypot components. The React frontend and some supporting functionality remain incomplete.

### 1.3 Testing Objectives

The main testing objectives were:

1. Verify implemented backend functionality.
2. Evaluate authentication and authorization behavior.
3. Test event ingestion and input validation.
4. Evaluate API performance under a controlled workload.
5. Verify recovery after repeated invalid requests.
6. Measure automated Go test coverage.
7. Identify potential security and code-quality issues using SonarQube.
8. Map test evidence to the functional and non-functional requirements.
9. Identify unimplemented or insufficiently verified requirements.

## 2. Testing Scope

### 2.1 In-Scope Components

The following components were included in the available testing activities:

| Component | Testing Scope |
|---|---|
| Go REST API | API behavior, health checks and request handling |
| Authentication | Registration, login, password handling and JWT validation |
| Authorization | Middleware and role-based access checks |
| Event ingestion | Input validation, event submission and storage interaction |
| Detection engine | Detection logic and rule evaluation |
| Alert management | Alert handling and status updates |
| PostgreSQL | Database connectivity and tested database operations |
| Honeypots | SSH, HTTP and simulated API event integration |
| Source code quality | Static analysis using SonarQube Cloud |

### 2.2 Out-of-Scope or Incomplete Components

The following areas could not be fully tested:

- React dashboard functionality and frontend states.
- Complete application-level audit logging.
- Complete honeypot management functionality.
- Full clean-environment installation and reproduction.
- Complete automated schema-conformance testing across all integrations.

These limitations are reflected in the traceability matrix.

## 3. Test Environment and Tools

### 3.1 Test Environment

Testing was performed in a local development environment.

| Item | Environment |
|---|---|
| Operating system | Linux Mint |
| Backend language | Go |
| Database | PostgreSQL |
| Honeypot implementation | Python |
| Frontend technology | React (planned; not yet implemented) |
| API communication | HTTP during local development |
| Test data | Synthetic event data and test requests |
| Deployment environment | Local development machine |

### 3.2 Testing Tools

The following tools and commands were used:

| Tool | Purpose |
|---|---|
| Go testing package | Automated backend unit and handler tests |
| `go test` | Execute Go tests |
| Go coverage tools | Measure statement coverage |
| `curl` | Send API requests and inspect HTTP responses |
| PostgreSQL | Verify database connectivity and event storage |
| SonarQube Cloud | Static code analysis and security issue identification |
| Git and GitHub | Version control and storage of testing evidence |

## 4. Testing Strategy and Methodology

A combination of automated and manual testing was used.

### 4.1 Automated Testing

Go automated tests were used to verify implemented backend components, including:

- Authentication and registration.
- Password handling.
- JWT generation and validation.
- Authentication and authorization middleware.
- Event handler behavior.
- Detection engine behavior.
- Alert handler behavior.
- API health functionality.

The available test inventory contains 44 Go test functions across 10 test files.

### 4.2 Manual Testing

Manual API testing was performed using HTTP requests to verify behavior that required running services and database connectivity.

Manual checks included:

- API health endpoint responses.
- PostgreSQL connectivity.
- Authentication and authorization responses.
- Event submission and validation.
- Performance under a 100-request workload.
- Recovery after repeated invalid requests.
- Honeypot event integration.

### 4.3 Static Analysis

SonarQube Cloud was used to analyze the source code for security, reliability and maintainability issues.

The analysis identified two HTTP-related security findings. These findings were documented with their context, risks and recommended deployment mitigations.

## 5. Functional Testing Results

Functional testing focused on the implemented backend behavior.

The following table summarizes the current functional requirement status.

| Requirement | Main Testing Evidence | Status |
|---|---|---|
| FR-01: User Authentication | Registration, login, password hashing and JWT tests | Automated tests passed |
| FR-02: Role-Based Authorization | Middleware and role authorization tests | Automated tests passed |
| FR-03: Honeypot Management | No dedicated automated management tests identified | Not verified |
| FR-04: Event Ingestion | Event handler tests and manual honeypot integration checks | Partially verified |
| FR-05: Event Normalization and Storage | Event validation and handler-level storage interaction tests | Partially verified |
| FR-06: Detection Rules and Alerts | Detection engine and alert handler tests; manual alert verification | Passed for implemented behavior |
| FR-07: Dashboard and Event Search | Backend event listing, pagination and alert API tests | Partially verified |
| FR-08: Audit Logging | Audit database table exists, but complete application-level audit testing is outstanding | Not verified |

The detailed requirement-to-test mapping is available in:

`docs/tests/coverage/traceability_matrix.md`

## 6. Important Non-Functional Tests and Results

This section introduces the most important non-functional tests, their results and how those results should be interpreted.

### 6.1 NFR-01: Authentication and Authorization Responses

**Objective:** Verify that protected API endpoints reject unauthenticated requests and allow authorized requests.

**Testing approach:**

- Send requests without authentication.
- Send authenticated requests to protected endpoints.
- Verify the resulting HTTP status codes.

**Results:**

- Unauthenticated event and alert requests returned HTTP 401.
- Authenticated event retrieval returned HTTP 200.

**Interpretation:**

The results demonstrate that authentication enforcement works for the tested endpoints. HTTP 401 indicates that a valid authentication credential is required, while HTTP 200 indicates successful access for the authenticated request.

The results do not establish that every protected endpoint has been exhaustively tested.

**Status:** Passed for tested endpoints.

### 6.2 NFR-02: Input Validation and Error Handling

**Objective:** Verify that the API rejects malformed or invalid event submissions and remains capable of processing valid requests.

**Testing approach:**

The API was tested with:

- Invalid JSON.
- Missing timestamps.
- Empty source values.
- Invalid event-data types.
- Unsupported content types.

**Results:**

| Test Input | Expected Result | Observed Result |
|---|---|---|
| Invalid JSON | HTTP 400 | HTTP 400 |
| Missing timestamp | HTTP 400 | HTTP 400 |
| Empty source | HTTP 400 | HTTP 400 |
| Invalid event-data type | HTTP 400 | HTTP 400 |
| Unsupported content type | HTTP 415 | HTTP 415 |
| Valid event after invalid requests | HTTP 201 | HTTP 201 |

**Interpretation:**

The API correctly rejected the tested invalid inputs and subsequently accepted a valid event. This indicates that the tested validation paths handle errors without preventing later valid requests.

**Status:** Passed.

### 6.3 NFR-03: Event-Ingestion Performance

**Objective:** Verify that event ingestion remains below the defined response-time target of 500 milliseconds.

**Testing approach:**

A workload of 100 valid event submissions was sent to the API with PostgreSQL available.

The response times were recorded and analyzed.

**Results:**

| Measurement | Result |
|---|---:|
| Total requests | 100 |
| Successful requests | 100 |
| Failed requests | 0 |
| Average response time | 1.64 ms |
| p95 response time | 2.29 ms |
| Maximum response time | 6.15 ms |
| Target response time | 500 ms |

**Interpretation:**

All 100 requests completed successfully. The maximum recorded response time was 6.15 milliseconds, substantially below the 500-millisecond target.

The p95 result means that 95% of the recorded requests completed within approximately 2.29 milliseconds.

These results indicate good response-time performance under the tested local workload. They should not be interpreted as proof of performance under large-scale concurrent production traffic.

**Status:** Passed.

### 6.4 NFR-04: Recovery After Invalid Requests

**Objective:** Verify that repeated invalid requests do not cause the API to stop responding or require a restart.

**Testing approach:**

- Submit 100 malformed requests.
- Observe the returned HTTP responses.
- Check whether the API remains operational.
- Submit a valid event after the invalid requests.

**Results:**

| Measurement | Result |
|---|---:|
| Malformed requests submitted | 100 |
| Invalid requests rejected | 100 |
| Expected invalid-request response | HTTP 400 |
| API restart required | No |
| Subsequent valid event | HTTP 201 |

**Interpretation:**

The API successfully rejected all 100 malformed requests and remained operational. The subsequent valid request was accepted without restarting the service.

This demonstrates recovery for the tested invalid-request scenario.

**Status:** Passed.

### 6.5 NFR-05: Audit Completeness and Sensitive-Data Exclusion

**Objective:** Verify that security-relevant activities are recorded and that sensitive information is not exposed in audit records.

**Testing approach and evidence:**

The database migration includes an `audit_logs` table.

However, complete application-level audit logging, audit completeness and exclusion of sensitive information have not been fully implemented or verified.

**Interpretation:**

The existence of an audit-log table alone does not demonstrate that the application records all required activities or excludes secrets correctly.

Additional implementation and testing are necessary.

**Status:** Not verified.

### 6.6 NFR-06: Backend Access-Control Enforcement

**Objective:** Verify that backend operations enforce role-based permissions.

**Testing approach:**

Automated middleware tests checked administrator and analyst permissions.

The tested role scenarios included:

- Administrator accessing an administrator-protected operation.
- Analyst accessing an analyst-permitted operation.
- Analyst attempting an administrator-only operation.

Live API checks also tested authenticated and unauthenticated access.

**Results:**

| Scenario | Observed Result |
|---|---|
| Administrator accessing permitted operation | HTTP 200 |
| Analyst accessing permitted operation | HTTP 200 |
| Analyst attempting administrator-only operation | HTTP 403 |
| Request without authentication | HTTP 401 |

**Interpretation:**

The middleware tests demonstrate that the tested role restrictions are enforced. HTTP 403 indicates that the request was authenticated but the role did not have permission.

However, additional live testing with separate lower-privilege accounts and administrative operations remains necessary.

**Status:** Partially verified.

### 6.7 NFR-07: Dashboard State Handling

**Objective:** Verify frontend behavior for loading, empty results and API errors.

**Testing approach and evidence:**

The React frontend has not yet been implemented.

Consequently, the following scenarios could not be tested:

- Loading indicators.
- Empty search results.
- API error messages.
- Dashboard behavior when the backend is unavailable.

**Interpretation:**

This requirement remains unverified because the required frontend functionality is not yet available.

**Status:** Not verified.

### 6.8 NFR-08: Common Event Schema

**Objective:** Verify that different honeypot implementations produce events using a common structure.

**Testing approach and evidence:**

The SSH, HTTP and simulated API honeypot implementations were inspected and manually tested for the common event fields:

- `source`
- `event_type`
- `occurred_at`
- `event_data`

**Interpretation:**

The available evidence indicates that the honeypot implementations use the intended common event structure.

However, a complete automated schema-conformance test across all integrations remains outstanding.

**Status:** Partially verified.

### 6.9 NFR-09: Automated Test Coverage

**Objective:** Measure how much of the implemented Go source code is executed by automated tests.

**Testing approach:**

Go's built-in testing and coverage tools were used to generate a coverage profile and summary.

The measured overall Go statement coverage was 50.8%.

**Package-level results:**

| Package | Statement Coverage |
|---|---:|
| `cmd/api` | 13.5% |
| `internal/alerts` | 62.4% |
| `internal/auth` | 76.6% |
| `internal/database` | 0.0% |
| `internal/detection` | 81.4% |
| `internal/events` | 81.1% |
| **Overall** | **50.8%** |

The test inventory contains 44 Go test functions across 10 test files.

**Interpretation:**

The overall coverage of 50.8% means that approximately half of the measured Go statements were executed during the coverage run.

The authentication, detection and event packages have comparatively higher coverage. The database package has 0% measured statement coverage, indicating a significant testing gap for its implementation.

Coverage measures executed statements; it does not prove that every requirement or possible behavior has been tested.

**Status:** Partially verified.

### 6.10 NFR-10: Reproducible Development Setup

**Objective:** Verify that the documented development setup can be used to run the backend and connect to PostgreSQL.

**Testing approach and evidence:**

- The README setup instructions were used to build and run the API.
- The API health endpoint was checked.
- The database health endpoint was checked.
- Go tests were executed.

The `/health/db` endpoint returned HTTP 200 and reported that the database was connected.

**Interpretation:**

The results demonstrate that the development environment was successfully used to run the backend and connect to PostgreSQL.

However, installation and execution in a completely clean environment have not been independently verified.

**Status:** Passed with qualification.

## 7. Code Coverage Analysis

The Go coverage analysis produced an overall statement coverage result of 50.8%.

The detailed coverage artifacts are stored in:

- `docs/tests/coverage/coverage.out`
- `docs/tests/coverage/code_coverage.txt`

The coverage result should be interpreted together with the requirements traceability matrix.

A requirement may be implemented but have insufficient automated coverage. Similarly, a high package-level coverage percentage does not establish that all functional requirements have been satisfied.

The database package's 0% coverage and the incomplete frontend and audit functionality are important areas for future testing work.

## 8. SonarQube Static Analysis

### 8.1 Analysis Overview

SonarQube Cloud was used to analyze the HIVE source code.

The reviewed dashboard reported:

| Metric | Result |
|---|---|
| Security rating | B |
| Open security issues | 2 |
| Reliability rating | A |
| Open reliability issues | 0 |
| Maintainability rating | A |
| Open maintainability issues | 0 |
| Code duplication | 15.1% |
| Code coverage | Not available in automatic analysis |
| Quality Gate | Not computed |

### 8.2 Security Findings

SonarQube identified two findings with the message:

**Using HTTP protocol is insecure.**

Affected files:

- `honeypots/http_honeypot.py`
- `honeypots/api_honeypot.py`

Both files use the default backend URL:

```python
BACKEND_URL = setting("BACKEND_URL", "http://localhost:8080")
```

The honeypots use this URL to submit collected events to the HIVE backend.

### 8.3 Risk Analysis

The current default configuration is intended for local development and demonstration.

When `localhost` is used, communication takes place on the same computer. However, HTTP does not encrypt transmitted data.

If the backend URL is overridden to point to a remote server, event data could be exposed to interception or modification during transmission.

The honeypot listeners also intentionally use HTTP to simulate insecure services and observe attacker interactions.

### 8.4 Mitigation Strategies

The following safeguards are recommended:

1. Keep the backend and honeypot listeners restricted to localhost during local development unless controlled network exposure is required.
2. Require HTTPS for remote backend communication.
3. Configure TLS and verify server certificates for remote deployments.
4. Avoid transmitting real credentials or sensitive production information through the honeypots.
5. Restrict network access to honeypot services.
6. Monitor honeypot activity and review collected events.

The two findings remain open pending final review. They have not been classified as false positives because the code genuinely uses HTTP.

### 8.5 Quality Gate and Coverage Limitations

The reviewed SonarQube dashboard displayed the Quality Gate as Not computed.

Coverage was also unavailable because the project was using automatic analysis rather than a CI-based analysis configuration that imports the Go coverage report.

Therefore, the dashboard does not establish that the project passed the Quality Gate, and its unavailable coverage metric should not be interpreted as zero coverage.

The separate Go coverage report provides the measured 50.8% statement coverage.

The detailed findings and mitigation discussion are available in:

`docs/tests/quality/sonarqube-findings.md`

## 9. Overall Test Assessment

The available evidence demonstrates that several implemented backend components have passed their automated and manual tests.

The main positive results include:

- Authentication and authorization checks for tested endpoints.
- Input validation and error handling.
- Successful processing of 100 valid event submissions.
- Response times below the defined 500 ms target.
- Recovery after 100 malformed requests.
- Detection and alert handling tests.
- Successful PostgreSQL connectivity.

However, the testing activities also identified important limitations:

- The React frontend remains unimplemented.
- Complete application-level audit logging is not verified.
- Honeypot management lacks dedicated verification evidence.
- Database event-store methods have 0% measured statement coverage.
- The overall Go statement coverage is 50.8%.
- Two HTTP-related SonarQube security findings remain open.
- The SonarQube Quality Gate has not been computed.
- A clean-environment setup reproduction test remains outstanding.

The results indicate that the current backend prototype has working and tested functionality, but the project is not yet fully verified against all specified requirements.

## 10. Conclusion

The HIVE testing activities provided evidence about the correctness, performance and security characteristics of the implemented backend components.

Automated Go tests, manual API checks, performance measurements, recovery testing, coverage analysis and SonarQube static analysis were used to evaluate the current implementation.

The performance and recovery tests produced positive results under the tested local conditions. Authentication, authorization, event validation, detection and alert handling also have supporting test evidence.

At the same time, the analysis identified incomplete functionality and areas requiring additional verification, particularly the frontend, audit logging, database testing and remote communication security.

The testing results should therefore be considered an assessment of the current implementation rather than proof that every project requirement has been completed.

Future work should prioritize the outstanding requirements, improve automated coverage, complete audit logging, implement and test the frontend, and configure encrypted communication for remote deployment.

## 11. Testing Evidence and References

The following files contain the supporting testing artifacts:

| Artifact | Repository Location |
|---|---|
| Requirements traceability matrix | `docs/tests/coverage/traceability_matrix.md` |
| Go coverage summary | `docs/tests/coverage/code_coverage.txt` |
| Go coverage profile | `docs/tests/coverage/coverage.out` |
| Non-functional test cases and results | `docs/tests/non-func-tests/test-cases.md` |
| SonarQube findings and mitigation strategies | `docs/tests/quality/sonarqube-findings.md` |

These artifacts provide the detailed evidence supporting the testing results and conclusions in this document.
