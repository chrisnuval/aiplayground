# Investigation: Write unit tests for storing Bulacan properties in the database

## Problem Analysis
The current implementation of storing Bulacan properties in the database lacks unit tests, which can lead to bugs that are hard to identify and fix. Additionally, there is no integration testing to ensure the interaction between the application and the database works as expected.

## Approach
To address this issue, we will write unit tests using table-driven approach with `t.Parallel()` to improve test execution speed. We will mock all external dependencies such as the database connection and use a real database for integration testing. The target coverage for business logic should be 80% or more.

### Steps:
1. **Unit Tests**:
   - Write unit tests for storing properties in the database.
   - Use table-driven tests to cover various scenarios, including successful storage and error handling.
   - Mock the database connection using a mocking library like `testify/mocks`.

2. **Integration Tests**:
   - Write integration tests with the `//go:build integration` build tag.
   - Use a real database (e.g., PostgreSQL) to ensure that the application interacts with the database correctly.
   - Ensure that the integration tests are only run when necessary, such as on merge or release.

### Files Changed
- `internal/storage/bulacan_storage.go`
- `internal/storage/bulacan_storage_test.go`
- `tests/integration/storage_integration_test.go`

---

