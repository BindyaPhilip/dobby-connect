# NITA-U PDPO Core API
## Getting Started

### Prerequisites

*   Go (version 1.18 or higher)
*   Docker
*   Make

### Build and Run

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/your-repo/xyz.git
    cd xyz
    ```

2.  **Install dependencies:**
    ```bash
    go mod tidy
    ```

3.  **Build the application:**
    ```bash
    make build
    ```

4.  **Run the application:**
    ```bash
    make run
    ```

The API will be available at `http://localhost:8080`.

## Project Structure

The project is organized into the following key directories:

*   `api/`: Contains the HTTP handlers and middleware for the API.
*   `auth/`: Handles authentication and authorization.
*   `cmd/`: The main entry point of the application.
*   `config/`: Manages application configuration.
*   `external/`: Contains clients for external services.
*   `internal/`: The core business logic of the application.
    *   `app/`: Contains the different services or domains of the application.
    *   `store/`: Manages data access and persistence.
*   `pkg/`: Contains shared utility packages.

## API Endpoints