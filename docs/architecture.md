# KoganX Crypto Architecture

## Overview

KoganX Crypto is designed as a microservice-based crypto wallet and portfolio platform.

The application is split into independent services. Each service owns its own business logic and data. Services communicate through HTTP for direct requests and RabbitMQ for asynchronous events.

## High-Level Architecture

```text
Frontend
   |
   v
api-gateway
   |
   |---- auth-service
   |---- wallet-service
   |---- asset-service
   |---- transaction-service
   |---- price-service
```

In future versions, asynchronous communication will be added:

```text
transaction-service
   |
   v
RabbitMQ
   |
   |---- wallet-service
   |---- notification-service
   |---- audit-service
```

## Services

## api-gateway

The `api-gateway` is the single entry point for the frontend.

Responsibilities:

- receive HTTP requests from frontend
- validate access token for protected routes
- extract user_id from JWT
- forward requests to internal services
- return unified API responses
- hide internal service structure from frontend

Example routes:

```text
/api/v1/auth/*
/api/v1/wallets
/api/v1/assets
/api/v1/transactions
/api/v1/prices
/api/v1/portfolio
```

## auth-service

The `auth-service` handles authentication and authorization.

Responsibilities:

- user registration
- login
- password hashing
- JWT access tokens
- refresh tokens
- logout
- account deletion
- current user endpoint

Main entities:

- users
- refresh_tokens

## wallet-service

The `wallet-service` manages user wallets and balances.

Responsibilities:

- create wallet
- get user wallets
- get wallet by id
- rename wallet
- deactivate wallet
- store wallet balances
- calculate wallet balance by assets

Main entities:

- wallets
- wallet_balances

## asset-service

The `asset-service` stores supported crypto assets.

Responsibilities:

- provide list of supported assets
- provide asset details
- enable or disable assets

Main entities:

- assets

Example assets:

- BTC
- ETH
- USDT
- TON
- SOL

## transaction-service

The `transaction-service` manages demo transactions.

Responsibilities:

- create deposit transaction
- create withdraw transaction
- create transfer transaction
- store transaction history
- update transaction status

Main entities:

- transactions

Transaction types:

- deposit
- withdraw
- transfer

Transaction statuses:

- pending
- completed
- failed

## price-service

The `price-service` provides crypto price data.

Responsibilities:

- fetch prices from external API
- cache prices in Redis
- provide current asset prices
- provide prices for portfolio calculation

Possible storage:

- Redis for current prices
- PostgreSQL for price history in future versions

## Data Ownership

Each service should own its data.

Example:

```text
auth-service owns users and refresh_tokens
wallet-service owns wallets and wallet_balances
asset-service owns assets
transaction-service owns transactions
price-service owns prices
```

Other services should not directly access another service database.

## Communication

### HTTP

Used for direct request-response operations.

Examples:

```text
api-gateway -> auth-service
api-gateway -> wallet-service
api-gateway -> transaction-service
wallet-service -> price-service
```

### RabbitMQ

Used for asynchronous events.

Future events:

```text
user.registered
wallet.created
transaction.created
transaction.completed
account.deleted
```

## Infrastructure

The project uses:

- Docker Compose for local development
- PostgreSQL for persistent storage
- Redis for cache
- RabbitMQ for async events
- goose for migrations
- Makefile for common commands

## Future Improvements

Possible future services:

- notification-service
- audit-service
- blockchain-service
- analytics-service

Possible future features:

- refresh token rotation
- session management
- 2FA
- WebSocket notifications
- testnet blockchain integration
- OpenAPI documentation
