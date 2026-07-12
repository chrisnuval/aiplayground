# Investigation: Write integration tests for dynamic property loading

## Problem Analysis

The current implementation of the `PropertyLoader` service in our application needs to be tested comprehensively. The service is responsible for dynamically loading properties based on configuration files and environment variables. There are two main areas that need testing:

1. **Unit Tests**: Verify the functionality of individual methods within the `PropertyLoader` service, including parsing configuration files and handling environment variables.
2. **Integration Tests**: Test the interaction between the `PropertyLoader` service and a database layer to ensure that properties are correctly stored and retrieved.

The existing codebase lacks comprehensive tests for these critical components, which could lead to regressions if changes are made in the future.

## Approach

### Unit Tests
- We will use table-driven tests with `t.Parallel()` to test various scenarios such as:
  - Parsing valid configuration files.
  - Handling different types of environment variables (e.g., integers, strings).
  - Gracefully handling invalid or missing configurations.

We will mock all external dependencies to ensure that our unit tests are focused solely on the behavior of the `PropertyLoader` service.

### Integration Tests
- We will write integration tests with the `//go:build integration` tag to test the interaction between the `PropertyLoader` service and a database layer.
- The integration tests will cover:
  - Storing properties in the database.
  - Retrieving properties from the database.
  - Handling edge cases such as duplicate keys or missing keys.

We will use `testcontainers` to spin up a PostgreSQL container for testing purposes, ensuring that our integration tests are isolated and repeatable.

### Files Changed
- **internal/property_loader/property_loader.go**: Implementation of the `PropertyLoader` service.
- **internal/property_loader/property_loader_test.go**: Unit tests for the `PropertyLoader` service.
- **tests/integration/property_loader_integration_test.go**: Integration tests for the `PropertyLoader` service with database interaction.

## Output Format

