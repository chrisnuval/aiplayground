# Investigation: Add unit tests for API city query parameter

## Problem Analysis

The current implementation does not have unit tests covering the `GetPropertiesByCity` function. This function is crucial for querying properties based on the city name and should be thoroughly tested to ensure its correctness.

### What Needs to Change:
1. **Unit Tests**: Add unit tests for the `GetPropertiesByCity` function.
2. **Mocking Dependencies**: Mock the database calls within the function to isolate the business logic.
3. **Test Coverage**: Ensure that the tests cover various scenarios, including successful queries and error handling.

## Approach

To address these requirements, we will:
1. **Create a new test file** in the same directory as `city_service.go` named `city_service_test.go`.
2. **Write table-driven unit tests** for the `GetPropertiesByCity` function.
3. **Use mock libraries** to simulate database interactions.
4. **Ensure 80%+ coverage** on the changed business logic.

### Specific Lines/Variables:
- `city_service.go`: The `GetPropertiesByCity` function and its dependencies.
- `city_service_test.go`: The new test file with unit tests for `GetPropertiesByCity`.

## Files Changed
- `internal/services/city/city_service.go`
- `internal/services/city/city_service_test.go`

---

