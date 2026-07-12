# Investigation: Add integration tests for end-to-end flow

## Problem Analysis
The current application lacks comprehensive end-to-end (e2e) integration tests, which are crucial for ensuring that all components work together seamlessly. Without these tests, we have no guarantees about the behavior of the system as a whole when multiple services interact.

## Approach
To address this issue, I will implement e2e tests using a testing framework suitable for HTTP APIs, such as `net/http/httptest` and `testing`. These tests will simulate requests to the API endpoints and verify that they produce the expected responses. Additionally, I will use mock dependencies where necessary to isolate the behavior of the API layer from its underlying services.

## Files Changed
- `internal/api/end-to-end_test.go`
- `internal/domain/mocks/user_mock.go` (if mocks are required)
