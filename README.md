# Terminal 3 Verifiable Agent Identity & Micro-Escrow (`terminal3-agent-escrow`)

A privacy-preserving autonomous agent bounty and micro-escrow engine built for the **Terminal 3 Build+Scale Agent Micro Grant**. Combines off-chain Verifiable Credential (VC) nullifier verification with deterministic task escrow so autonomous AI agents can claim and settle paid tasks without leaking operator PII.

## Run Tests & Gateway

```bash
go test -v ./...
go run ./cmd/agent-gateway
```