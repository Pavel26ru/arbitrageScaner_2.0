# Arbitrage Scanner 2.0

A high-performance cryptocurrency arbitrage scanner written in Go. This application connects to multiple exchanges via WebSockets to stream real-time order book data and identify potential arbitrage opportunities.

## Key Features

*   **Real-Time Scanning:** Utilizes WebSockets for low-latency price updates from exchanges.
*   **Multi-Exchange Support:** Designed for easy extensibility to support numerous cryptocurrency exchanges, thanks to a factory-based architecture. (Currently supports Bybit and Gate.io).
*   **Scalable Architecture:** Built with clean architecture principles, separating domain logic from transport and implementation details, making it robust and maintainable.
*   **Graceful Shutdown:** Leverages Go's `context` package to manage the lifecycle of scanner goroutines, ensuring clean and predictable shutdowns.
*   **Configuration-Driven:** API keys and other sensitive settings are managed securely via environment variables.

## Architecture Overview

*   `/cmd`: Contains the main application entry point.
*   `/internal/app`: Houses the core application logic, including the `RunScanner` (the main arbitrage scanning process) and the exchange factory for dynamic exchange client creation.
*   `/internal/domain`: Defines core business entities, types, and interfaces (e.g., `Exchange` interface, `Instrument`, `Price`, `StartRequest`).
*   `/internal/exchange`: Contains concrete implementations for each supported exchange client (e.g., `/bybit`, `/gate`). Each exchange package registers itself with the factory during initialization.
*   `/internal/transport/http`: Provides HTTP handlers for interacting with the scanner, allowing users to start and stop scanning sessions.

## Technologies Used

*   **Go:** The primary programming language for its concurrency features and performance.
*   **WebSockets:** For real-time, low-latency data streaming from exchanges.
*   **Goroutines & Channels:** Go's native concurrency primitives for efficient parallel processing.
*   **`context` Package:** For managing request-scoped values, cancellation signals, and deadlines across API boundaries and between goroutines.

## Getting Started

Follow these steps to get the Arbitrage Scanner 2.0 up and running on your local machine.

### Prerequisites

*   Go (version 1.20 or higher recommended)
*   `git`
*   `curl` (for testing the API)

### 1. Clone the Repository

```bash
git clone https://github.com/Pavel26/scaner_2.0.git # Replace with actual repo URL
cd scaner_2.0
```

### 2. Configure Environment Variables

Create a `.env` file in the project root directory by copying the provided `.env.example`.

```bash
cp .env.example .env
```

Edit the `.env` file and fill in your API keys for the exchanges you wish to use. While public endpoints (like price streams) might not require keys, private endpoints (for placing orders, etc.) will. For a basic setup, you can leave them empty if you only intend to test price streaming.

```ini
# .env example
BYBIT_API_KEY=your_bybit_api_key_here
BYBIT_SECRET_KEY=your_bybit_secret_key_here

GATE_API_KEY=your_gate_api_key_here
GATE_SECRET_KEY=your_gate_secret_key_here
```

### 3. Run the Application

Navigate to the project root and run the main application:

```bash
go run cmd/main.go
```

The server will start on `http://localhost:8080`.

### 4. Interact with the API

#### Start a Scanning Session

Send a `POST` request to the `/start` endpoint with the desired exchanges, coin, deposit, and spread. The server will return a unique ID for your scanning session.

```bash
curl -X POST http://localhost:8080/start -H "Content-Type: application/json" -d '{
    "exchanges": ["bybit", "gate"],
    "coin": "SOLUSDT",
    "deposit": 100,
    "spread": 0.5
}'
```

Example Response:
```
✅ Scanner started with ID: SOLUSDT-bybit-gate
```

#### Stop a Scanning Session

To stop an active scanning session, send a `POST` request to the `/stop` endpoint, providing the `id` of the scanner you wish to terminate as a query parameter.

```bash
curl -X POST "http://localhost:8080/stop?id=SOLUSDT-bybit-gate"
```

Example Response:
```
✅ Scanner with ID 'SOLUSDT-bybit-gate' requested to stop.
```

## Future Improvements

This project serves as a robust foundation for a full-fledged arbitrage trading system. Potential future enhancements include:

*   **Arbitrage Execution Logic:** Implementing the actual order placement and trade execution based on identified opportunities.
*   **Persistent Trade History:** Storing trade records in a database for analysis and auditing.
*   **User Authentication & Management:** Integrating user accounts and secure API key management.
*   **Web-Based User Interface:** Developing a frontend application for easier interaction, monitoring, and configuration.
*   **Expanded Exchange Support:** Adding more cryptocurrency exchanges to broaden arbitrage opportunities.
*   **Comprehensive Testing:** Enhancing test coverage with unit, integration, and end-to-end tests, including mocking external API calls.