# Connect RPC Getting Started

This repository contains my implementation of the official Connect RPC Go Getting Started tutorial.

## 🚀 Tech Stack

- Go
- Connect RPC
- Protocol Buffers
- Buf

## 📌 Features

- Created a Connect RPC service using Protocol Buffers
- Generated Go code with Buf
- Implemented a Connect RPC server
- Built a Connect RPC client
- Tested client-server communication

## 📂 Project Structure

```
connectrpc-learning/
├── cmd/
│   ├── client/
│   └── server/
├── gen/
├── proto/
├── buf.gen.yaml
├── buf.yaml
├── go.mod
└── README.md
```

## ▶️ Run the Server

```bash
go run ./cmd/server/main.go
```

## ▶️ Run the Client

```bash
go run ./cmd/client/main.go
```

## 📖 Reference

This project follows the official Connect RPC Go Getting Started tutorial.
