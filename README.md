# Digital Wallet Application

A Go-based digital wallet application allowing users to register, login, check balance, and withdraw funds.

## Prerequisites

- Go 1.22+
- PostgreSQL

## Setup

1. **Clone the repository** (if not already present).
2. **Setup Database**:
   - Create a PostgreSQL database named `wallet_db`.
   - Update `.env` file with your database credentials.

3. **Install Dependencies**:
   ```bash
   go mod tidy
   ```

4. **Run the Application**:
   ```bash
   go run cmd/api/main.go
   ```

## API Endpoints

### Authentication

- **Register**
  - `POST /register`
  - Body: `{ "name": "John Doe", "email": "john@example.com", "password": "password123" }`

- **Login**
  - `POST /login`
  - Body: `{ "email": "john@example.com", "password": "password123" }`
  - Returns: `{ "token": "jwt_token_here" }`

### Wallet (Requires Bearer Token)

- **Get Balance**
  - `GET /wallet/balance`
  - Headers: `Authorization: Bearer <token>`

- **Withdraw**
  - `POST /wallet/withdraw`
  - Headers: `Authorization: Bearer <token>`
  - Body: `{ "amount": 500 }`

- **Deposit** (Bonus for testing)
  - `POST /wallet/deposit`
  - Headers: `Authorization: Bearer <token>`
  - Body: `{ "amount": 1000 }`
