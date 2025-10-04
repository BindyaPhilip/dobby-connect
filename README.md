# NITA-U PDPO Core API

This repository contains the core API for the NITA-U Personal Data Protection Office (PDPO) application.

## Getting Started

These instructions will get you a copy of the project up and running on your local machine for development and testing purposes.

### Prerequisites

*   Go (version 1.24.2 or higher)
*   Docker
*   Make

### Installation

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/nita-u-pdpo/pdpo-core-api.git
    cd pdpo-core-api
    ```

2.  **Set up environment variables:**

    Create a `.env` file from the example and fill in the required values for your local environment.
    ```bash
    cp env.example .env
    ```
    You will also need to create a `config.yaml` from the provided example:
    ```bash
    cp config.yaml.example config.yaml
    ```

3.  **Install dependencies:**
    ```bash
    make packages
    ```

4. **Run database migrations:**
   ```bash
   make migrate-up
   ```

5.  **Run the application:**
    ```bash
    make run
    ```

The API will be available at `http://localhost:8080` (or the port specified in your `.env` file).

## Project Structure

The project is organized into the following key directories:

*   `api/`: Contains the HTTP handlers, routes, and middleware.
*   `auth/`: Handles authentication and authorization logic.
*   `cmd/`: The main entry point of the application (`main.go`).
*   `config/`: Manages application configuration.
*   `external/`: Contains clients for external services.
*   `internal/`: The core business logic of the application.
    *   `app/`: Contains the different services or domains of the application.
    *   `store/`: Manages data access and persistence, including SQL queries and generated models.
*   `pkg/`: Contains shared utility packages.

## Database

This project uses `sqlc` to generate type-safe Go code from SQL queries. The database schema migrations are managed with `goose`.

*   **SQL queries:** `internal/store/sql/queries/`
*   **Migration files:** `internal/store/sql/migrations/`
*   **Generated models:** `internal/store/sql/db/`

### Migrations

To create a new migration:
```bash
make migration name=my_new_migration
```

To run migrations:
```bash
make migrate-up
```

To roll back migrations:
```bash
make migrate-down
```

## Testing

To run the test suite, use the following command:

```bash
make test
```

The tests are also run automatically on every push to the repository using GitHub Actions.

## CI/CD

This project uses GitHub Actions for continuous integration. The workflow definitions can be found in the `.github/workflows` directory.

*   `test.yaml`: Runs the test suite on every push.
*   `develop.yaml`: Deploys the application to the development environment.

## API Endpoints

The API endpoints are defined in the `api/http/http.go` file using the `gorilla/mux` router. Please refer to the source code for a detailed list of available endpoints.