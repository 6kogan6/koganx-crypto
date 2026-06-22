# KoganX Crypto

KoganX Crypto is a microservice-based crypto wallet and portfolio platform.

The project is designed as a serious backend application for managing demo crypto wallets, assets, balances, transactions and portfolio value. The first version does not work with real private keys, seed phrases or real blockchain transfers. Instead, it focuses on clean backend architecture, microservices, data consistency and API design.

## MVP

The MVP allows users to:

- register and log in
- create and manage wallets
- view crypto assets
- manage demo balances
- create demo transactions
- view transaction history
- track portfolio value in USD
- receive actual or cached crypto prices

## Tech Stack

- Go
- Gin
- PostgreSQL
- Redis
- RabbitMQ
- Docker Compose
- goose migrations
- JWT authentication
- React + Vite frontend in the future

## Project Structure

```text
koganx-crypto/
  services/
    api-gateway/
    auth-service/
    wallet-service/
    asset-service/
    transaction-service/
    price-service/

  deployments/
    docker-compose.yaml

  docs/
    mvp.md
    architecture.md

  README.md
```

## Services

### api-gateway

Single entry point for the frontend. It will route requests to internal services and validate access tokens for protected endpoints.

### auth-service

Handles user registration, login, refresh tokens, logout and account deletion.

### wallet-service

Handles user wallets, wallet balances and portfolio data.

### asset-service

Stores supported crypto assets such as BTC, ETH, USDT, TON and SOL.

### transaction-service

Handles demo deposits, withdrawals, transfers and transaction history.

### price-service

Fetches and caches crypto prices for portfolio calculation.

## Current Status

The project is under active development. The first completed service is `auth-service`.
