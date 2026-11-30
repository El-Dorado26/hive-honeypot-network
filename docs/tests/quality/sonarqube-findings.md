
# HIVE SonarQube Quality Analysis

**Project:** HIVE Honeypot Network  
**Analysis tool:** SonarQube Cloud  
**Quality Gate:** Sonar way  
**Review date:** 30 November 2026

## 1. Analysis Summary

The reviewed SonarQube dashboard reported:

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

## 2. Security Findings

SonarQube reported the following issue:

**Issue:** Using HTTP protocol is insecure.

**Affected files:**
- `honeypots/http_honeypot.py`
- `honeypots/api_honeypot.py`

Both files use the default backend URL:

```python
BACKEND_URL = setting("BACKEND_URL", "http://localhost:8080")
