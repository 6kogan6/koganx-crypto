# KoganX Crypto MVP

## Project Idea

KoganX Crypto is a microservice-based crypto wallet and portfolio platform.

The goal of the MVP is to build a serious backend application where users can manage demo crypto wallets, assets, balances, transactions and portfolio value.

The first version is not a real crypto custody wallet. It does not store private keys, seed phrases or perform real blockchain withdrawals. The MVP focuses on backend architecture, microservices, data modeling, authentication, transactions, prices and portfolio calculations.

## MVP Goals

The MVP should allow a user to:

1. Create an account
2. Log in and use protected endpoints
3. Create crypto wallets
4. View their wallets
5. View supported crypto assets
6. Perform demo transactions
7. See transaction history
8. View wallet balances
9. View total portfolio value in USD
10. Use crypto price data

## MVP Features

### 1. Authentication

Users can:

- register
- log in
- refresh access token
- log out
- get current user info
- delete account

This logic is handled by `auth-service`.

### 2. Wallets

Users can:

- create a wallet
- get a list of their wallets
- get one wallet by id
- rename a wallet
- deactivate a wallet

Example wallets:

- Main Wallet
- Trading Wallet
- Savings Wallet

### 3. Assets

The system has a list of supported crypto assets.

Initial assets:

- BTC
- ETH
- USDT
- TON
- SOL

Each asset should have:

- symbol
- name
- chain
- decimals
- is_active

### 4. Balances

Users can see balances for each wallet.

Example:

```text
BTC: 0.05
ETH: 1.2
USDT: 500
TON: 120
```

The system should also calculate total portfolio value in USD.

### 5. Demo Transactions

Users can create demo transactions.

Transaction types:

- deposit
- withdraw
- transfer

Transaction statuses:

- pending
- completed
- failed

In the first version, transactions may be completed immediately without real blockchain processing.

### 6. Prices

The system should provide crypto prices in USD.

Example:

```text
BTC/USD
ETH/USD
USDT/USD
TON/USD
SOL/USD
```

The `price-service` can fetch prices from an external API and cache them in Redis.

## Not Included in MVP

The MVP does not include:

- real private keys
- seed phrases
- real blockchain withdrawals
- real mainnet transactions
- exchange trading
- KYC
- 2FA
- WebSocket
- Kubernetes
- Kafka
- real money operations

These features can be added later in future versions.

## MVP Services

The MVP consists of:

```text
api-gateway
auth-service
wallet-service
asset-service
transaction-service
price-service
```

## Development Order

1. Initialize monorepo
2. Move existing auth-service into the monorepo
3. Prepare shared Docker Compose infrastructure
4. Create api-gateway
5. Create wallet-service
6. Create asset-service
7. Create transaction-service
8. Create price-service
9. Add frontend with React + Vite
