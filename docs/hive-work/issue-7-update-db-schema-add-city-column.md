# Investigation: Add 'city' column to database schema

### Problem Analysis
The current database schema for the `users` table does not include a `city` column. Adding this column is necessary to store the city information for each user. The existing codebase will need to be updated to accommodate this new column, including changes in the repository layer, service layer, and potentially the API layer.

### Approach
1. **Update the database schema**: Add a `city` column to the `users` table.
2. **Modify the repository layer**: Update the `Create`, `Update`, and `Get` methods to handle the new `city` column.
3. **Modify the service layer**: Ensure that the service logic correctly handles the `city` field when creating or updating users.
4. **Modify the API layer (if necessary)**: If the API exposes user data, update the handlers to include the new `city` field in responses.

### Files Changed
1. `internal/repository/user.go`
2. `internal/domain/user.go`
3. `internal/service/user.go`
4. `internal/api/handlers/user.go`
