# GovNet NFA Core API

This document provides an overview of the GovNet NFA Core API, its structure, and how to get started with it.

## Project Overview

The GovNet NFA Core API is a Go-based application that provides a comprehensive set of services for managing national forest access, including:

*   **Site and Reserve Management:** Managing forest sites and reserves.
*   **Activity Management:** Defining and managing activities within the forests.
*   **Booking and Permitting:** Handling bookings and issuing permits for forest access.
*   **Billing and Payments:** Managing financial transactions, invoices, and refunds.
*   **Tour Operator Management:** Managing tour operators and their applications.
*   **Concessionaire Management:** Managing concessionaires operating within the forests.
*   **Dashboard and Reporting:** Providing analytics and insights into the operations.

## Getting Started

### Prerequisites

*   Go (version 1.18 or higher)
*   Docker
*   Make

### Build and Run

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/your-repo/govnet-nfa.git
    cd govnet-nfa/core-api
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

The API is organized into the following resources:

### Sites

*   `POST /api/sites`: Create a new site.
*   `GET /api/sites/{id}`: Get a site by its ID.
*   `GET /api/sites`: List all sites.
*   `GET /api/sites/{id}/activity-fees`: List activity fees for a site.
*   `GET /api/sites/{id}/activity-slots`: List activity slots for a site.
*   `GET /api/sites/{id}/activities`: List activities for a site.
*   `POST /api/sites/slots`: List slots by site, activity, and date.
*   `PUT /api/sites/description`: Update a site's description.

### Reserves

*   `POST /api/reserves`: Create a new reserve.
*   `GET /api/reserves`: List all reserves.
*   `PUT /api/reserves/description`: Update a reserve's description.

### Activities

*   `POST /api/activities`: Create a new activity.
*   `GET /api/activities`: List all activities.
*   `POST /api/activities/fees`: Create an activity fee.
*   `POST /api/activities/slots`: Create an activity slot.
*   `PUT /api/activities/description`: Update an activity's description.

### Settings

*   `POST /api/settings/currencies`: Create a new currency.
*   `GET /api/settings/currencies`: List all currencies.
*   `GET /api/settings/locations`: List all locations.
*   `GET /api/settings/tourist-categories`: List all tourist categories.
*   `GET /api/settings/identity-documents`: List all identity documents.
*   `GET /api/settings/tourist-categories/{id}/identity-documents`: List identity documents for a tourist category.
*   `GET /api/settings/countries`: List all countries.

### Booking

*   `POST /api/bookings`: Create a new booking.
*   `POST /api/bookings/verify`: Verify a booking email.
*   `GET /api/bookings`: List all bookings.
*   `GET /api/bookings/{id}`: Get a booking by its ID.
*   `GET /api/bookings/search/{query}`: Search for a booking by reference.
*   `POST /api/bookings/start-operation`: Initiate a booking operation.
*   `POST /api/bookings/reschedule`: Reschedule a booking.
*   `POST /api/bookings/transfer`: Transfer a booking.
*   `POST /api/bookings/cancel`: Cancel a booking.
*   `POST /api/bookings/permit`: Create a permit for a booking.
*   `GET /api/verify-permit/{query}`: Verify a permit.
*   `POST /api/operator/bookings`: Create a booking for a tour operator.
*   `GET /api/operator/bookings`: List bookings for a tour operator.

### Billing

*   `GET /api/bookings/{id}/bill`: Get the bill for a booking.
*   `POST /api/bookings/payment`: Create a payment for a booking.
*   `POST /api/bookings/retry-payment`: Retry a payment for a booking.
*   `GET /api/billing/invoices`: List all invoices.
*   `GET /api/billing/invoices/{id}`: Get an invoice by its ID.
*   `GET /api/billing/refunds`: List all refunds.
*   `POST /api/billing/refunds/approve`: Approve a refund.
*   `POST /api/billing/refunds/reject`: Reject a refund.
*   `POST /api/validations/nin`: Validate a National Identification Number (NIN).
*   `POST /api/billing/check-prn`: Check the status of a Payment Registration Number (PRN).
*   `POST /api/billing/check-tin`: Check the status of a Taxpayer Identification Number (TIN).

### Operators

*   `POST /api/operators/applications`: Create a new tour operator application.
*   `GET /api/operators/applications`: List all tour operator applications.
*   `GET /api/operators/applications/{id}`: Get a tour operator application by its ID.
*   `POST /api/operators/applications/approve`: Approve a tour operator application.
*   `POST /api/operators/applications/reject`: Reject a tour operator application.
*   `GET /api/operators`: List all tour operators.

### Concessionaires

*   `POST /api/concessionaires`: Create a new concessionaire.
*   `GET /api/concessionaires`: List all concessionaires.

### Dashboard

*   `GET /api/dashboard/summary`: Get a summary of the dashboard data.
*   `GET /api/dashboard/visitors-by-category`: Get visitor data by category.
*   `GET /api/dashboard/net-revenue-by-site`: Get net revenue data by site.
*   `GET /api/dashboard/revenue-by-site-activity`: Get revenue data by site and activity.
*   `GET /api/dashboard/visitor-origins`: Get visitor origin data.
*   `GET /api/dashboard/net-revenue-trend`: Get the net revenue trend data.
