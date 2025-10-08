# 🪙 Zeno — Base Crypto Checkout Backend

A **secure**, **scalable**, and **developer-friendly** backend for accepting **USDC** and **ETH** payments on the **Base blockchain**, built with **Go**, **PostgreSQL**, and **GORM**.  
Zeno makes it easy to add crypto checkout to your app with just a few lines of code.

---

## Features

- **Crypto Checkout** — Accept **ETH** and **USDC** directly into your wallet.  
- **Base L2** — Enjoy low fees and fast confirmations.  
- **Dual Network Support** — Test seamlessly on **Base Sepolia** before going live.  
- **PostgreSQL + GORM** — Strongly typed ORM and schema management.  
- **Blockchain Listener** — Detects confirmed ETH and USDC payments in real-time.  
- **Environment Config** — Secure and centralized runtime configuration.  
- **Webhook Support** *(coming soon)* — Notify your app instantly when payments are confirmed.  
- **REST API** — Easily integrate from your React, Next.js, or backend service.

---

## Tech Stack

| Layer | Technology |
|-------|-------------|
| **Language** | Go (Golang) |
| **Framework** | Gin |
| **Database** | PostgreSQL |
| **ORM** | GORM |
| **Blockchain** | go-ethereum (Base RPC) |
| **Config** | `.env` via Viper |
| **Logging** | log / structured logs |
| **Architecture** | Clean, layered (handlers → services → repository → db) |

---

## Project Structure

```
zeno/
 ├── cmd/server/           # Main entrypoint
 ├── internal/
 │   ├── api/              # HTTP handlers (routes)
 │   ├── chain/            # Blockchain client + listener
 │   ├── config/           # Env config (Viper)
 │   ├── db/               # GORM setup + migrations
 │   ├── db/models/        # Merchant & Payment models
 │   ├── db/repositories/  # Repository layer
 │   └── server/           # Server boot logic
 ├── go.mod
 ├── go.sum
 └── README.md
```

---

## Getting Started

### 1. Clone the Repo

```bash
git clone https://github.com/sammyklan3/zeno.git
cd zeno
```

### 2. Set Up Environment Variables

Create `.env`:
```bash
cp .env.example .env
```

Example `.env`:
```env
DATABASE_URL=postgres://user:password@localhost:5432/zeno_db?sslmode=disable
PORT=8080
```

### 3. Create Database

```bash
createdb zeno_db
```

### 4. Run Migrations

Migrations are auto-applied on startup via GORM.  
You can also handle schema manually if needed.

### 5. Run the Server

```bash
go run cmd/server/main.go
```

Expected Output:
```
Starting Base listener... (testnet: true)
Connected to PostgreSQL
API running at http://localhost:8080
```

---

## Testnet Mode

Zeno automatically supports **Base Sepolia (Testnet)** for sandbox testing.  
Payments on testnet are detected and recorded just like mainnet.  

To test:
- Use the **Base Sepolia Faucet** for test ETH/USDC.
- Point your app to the testnet listener endpoint.

---

## API Overview (Coming Soon)

| Method | Endpoint | Description |
|---------|-----------|--------------|
| `POST` | `/api/payments` | Create new payment request |
| `GET` | `/api/payments/:id` | Check payment status |
| `POST` | `/api/merchants` | Register merchant |
| `POST` | `/api/webhooks` | Configure webhook (coming soon) |

---

## Future Roadmap

- [x] Base Mainnet & Testnet support  
- [x] ETH + USDC payment detection  
- [ ] Multi-chain support (Arbitrum, Optimism, Polygon)  
- [ ] Webhooks for real-time merchant updates  
- [ ] Merchant API keys & dashboard  
- [ ] Fiat on/off ramps  

---

## Development

Run with live reload (optional):
```bash
go install github.com/cosmtrek/air@latest
air
```

---

## Useful Commands

```bash
# Format code
go fmt ./...

# Run tests
go test ./...

# Build binary
go build -o zeno cmd/server/main.go
```

---

## Summary

Zeno is your **Go-powered crypto checkout backend** — lightweight, secure, and production-ready.  
You can run it locally, point it at Base Sepolia, and start testing payments instantly.  
Perfect for developers who want to accept **ETH** and **USDC** on **Base** with minimal setup.

---

> Built with using Go, GORM, and Base L2.
