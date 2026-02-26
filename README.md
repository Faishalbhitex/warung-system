# Warung System Telegram Bot

A Telegram bot for a "Warung System" built with Go, PostgreSQL, and Telebot. This project aims to provide a fast and interactive way for users to browse and inquire about products via Telegram.

## Features

-   **Product Catalog:** Users can request a list of available products, presented via a Reply Keyboard.
-   **Product Details (Text-Only Default):** By default, users get details (name, price per pack, calculated price per slop) of a specific product via a text message. Includes a cigarette emoji for interactivity.
-   **Image Request:** Users can explicitly request an image of a product using the `/img <product_name>` command.
-   **Slop Price Calculation:** Automatically calculates the price for one slop (10 packs) as `(price_per_pack * 10) - 2000`.
-   **Interactive Guide:** The `/start` command provides a concise guide on how to use the bot, formatted in Markdown.
-   **Processing Message Deletion:** A "memproses..." message is shown while the bot is handling a request and is automatically deleted upon response.
-   **Robust Timeout Handling:** Implemented robust timeout mechanisms with user feedback for network-related delays.

## Tech Stack

-   **Language:** Go (Golang)
-   **Database:** PostgreSQL 17
-   **Telegram Bot API:** `gopkg.in/telebot.v3`
-   **Database ORM/Query Builder:** `github.com/jmoiron/sqlx`
-   **PostgreSQL Driver:** `github.com/jackc/pgx/v5/pgxpool`
-   **Configuration Management:** `github.com/spf13/viper`

## Getting Started

### Prerequisites

-   Go 1.22+
-   PostgreSQL 17 (running on Termux or a local/remote server)
-   Telegram Bot Token (obtained from BotFather)

### Installation

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/your-username/warung-system.git
    cd warung-system
    ```

2.  **Initialize Go modules and install dependencies:**
    ```bash
    go mod tidy
    ```
    *(Note: `go mod init warung-system` was likely already run during initial setup)*

3.  **Set up Environment Variables:**
    Create a `.env` file in the project root with the following content:
    ```
    DB_DSN="postgres://shal:password@localhost:5432/warung_db?sslmode=disable"
    BOT_TOKEN="YOUR_TELEGRAM_BOT_TOKEN"
    IMAGE_BASE_DIR="/data/data/com.termux/files/home/warung-system/" # Base path to your project, 'img' will be appended internally
    ```
    *Replace `YOUR_TELEGRAM_BOT_TOKEN` with your actual bot token.*
    *Adjust `DB_DSN` if your PostgreSQL setup differs.*
    *Ensure `IMAGE_BASE_DIR` points to the correct absolute path of your project root, as `img/` will be appended internally to find images.*

4.  **Prepare PostgreSQL Database:**
    *   Ensure your PostgreSQL server is running (`pg_ctl -D $HOME/.warung_db start` if using Termux default setup).
    *   Create the database and user if they don't exist:
        ```bash
        psql -c "CREATE DATABASE warung_db;" # Connect as superuser (e.g., your Termux user) first
        psql -c "CREATE USER shal WITH PASSWORD 'password';" # Adjust password as needed
        psql -c "GRANT ALL PRIVILEGES ON DATABASE warung_db TO shal;"
        psql -d warung_db -c "GRANT CREATE ON SCHEMA public TO shal;"
        ```
    *   Execute the schema and seed data:
        ```bash
        psql -U shal -d warung_db -f init_db.sql
        ```
        *(The `init_db.sql` file should be in your project root.)*

### Running the Bot

Using `go run`:
```bash
go run cmd/bot/main.go
```
*(Note: For long-running processes, consider using `go build` and running the compiled binary in the background.)*

Using the compiled binary:
```bash
# Build the binary
go build -o warung-bot cmd/bot/main.go

# Run the binary in the background
./warung-bot &
```

The bot should start polling for updates. You can interact with it on Telegram:
-   Send `/start` for a guide.
-   Send product names (e.g., "Surya 12") for text-only info.
-   Send `/img <product_name>` (e.g., `/img Surya 12`) for product image and info.

## Testing

### Unit Tests

To run the unit tests for the repository and service layers:

1.  **Prepare a test database:**
    Create a separate PostgreSQL database for testing, e.g., `warung_test_db`.
    ```bash
    psql -c "CREATE DATABASE warung_test_db;"
    psql -c "GRANT ALL PRIVILEGES ON DATABASE warung_test_db TO shal;" # Use your test user
    psql -d warung_test_db -c "GRANT CREATE ON SCHEMA public TO shal;"
    ```
    Then, apply the schema to this test database:
    ```bash
    psql -U shal -d warung_test_db -f init_db.sql
    ```

2.  **Set `TEST_DB_DSN` environment variable:**
    ```bash
    export TEST_DB_DSN="postgres://shal:password@localhost:5432/warung_test_db?sslmode=disable"
    ```

3.  **Install testing dependencies:**
    ```bash
    go get github.com/stretchr/testify
    ```

4.  **Run tests:**
    ```bash
    go test ./...
    ```

## Project Structure

```
.
├── cmd/
│   └── bot/
│       └── main.go        # Entry point: Load Env, Connect DB, Start Polling, Register Handlers
├── internal/
│   ├── config/
│   │   └── config.go      # Struct for .env (DB_DSN, TOKEN, IMAGE_BASE_DIR)
│   ├── model/
│   │   └── product.go     # Go struct mapping to DB table 'products'
│   ├── repository/
│   │   └── product_repo.go # Logic Query to DB (GetByCode, GetAll, GetByName)
│   │   └── product_repo_test.go # Unit tests for repository
│   └── service/
│       └── bot_service.go  # Bot's business logic (Handle Updates, SendPhoto)
│       └── bot_service_test.go # Unit tests for service
├── pkg/
│   └── database/
│       └── postgres.go    # Init sqlx connection using pgxpool
└── docs/
    ├── ARCHITECTURE.md    # Application architecture overview
    ├── SCHEMA.md          # Database schema definition
    ├── TODO.md            # Project TODO list
    └── SUMMARY.md         # Project summary
```

## Makefile

To simplify common development tasks, a `Makefile` is provided:

-   `make build`: Builds the `warung-bot` binary.
-   `make run`: Runs the `warung-bot` binary in the background.
-   `make stop`: Stops the running `warung-bot` process.
-   `make clean`: Removes generated binaries and temporary files.

## Contributing

(Future section: Guidelines for contributions)

## License

(Future section: Project license information)
