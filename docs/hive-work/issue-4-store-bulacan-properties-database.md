# Investigation: Store scraped Bulacan properties in the database

## Problem Analysis
The current system scrapes property listings from various sources and processes them to extract relevant information. However, there is no mechanism to store this data persistently, which leads to potential data loss and inability to perform analytics or reporting on historical data.

To address this issue, we need to implement a persistent storage solution that can reliably store the scraped properties data in a database. This will allow us to retain historical data, perform queries, and build analytics reports based on the stored information.

## Approach
We will design and implement a database schema specifically for storing property listings. We will use PostgreSQL as the database due to its robustness, scalability, and support for complex queries. The database will include tables for properties, their attributes, and any related entities such as addresses or contact information.

Here are the steps we will take:

1. **Define the Database Schema**: Create tables to store property listings, their attributes, and any related entities.
2. **Implement Data Models**: Define Go structs that map to the database schema.
3. **Create Repository Layer**: Implement a repository interface and its concrete implementation using GORM (an ORM for Go) to interact with the PostgreSQL database.
4. **Integrate Data Storage in Scraper Logic**: Modify the existing scraper logic to store scraped data into the database.
5. **Error Handling and Logging**: Ensure proper error handling and logging throughout the database interaction process.

## Files Changed
- `internal/domain/property.go`: Define property-related structs and constants.
- `internal/repository/postgres.go`: Implement the repository interface using GORM for PostgreSQL.
- `internal/service/scraper.go`: Integrate database storage in the scraper logic.
- `migrations/*`: Create migration files to set up the database schema.
