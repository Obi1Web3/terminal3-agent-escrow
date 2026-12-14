package main

import (
"encoding/json"
"fmt"
"log"
"net/http"

"github.com/Obi1Web3/terminal3-agent-escrow/internal/escrow"
)

func main() {
ledger := escrow.NewLedger()
_, _ = ledger.PostTask("did:t3:sponsor1", "Verify Solana Liquidity Pool", 25000000, true)

http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
})

http.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
_ = json.NewEncoder(w).Encode(ledger.ListTasks())
})

fmt.Println("Terminal3 Agent Escrow Gateway listening on :8080")
log.Fatal(http.ListenAndServe(":8080", nil))
}