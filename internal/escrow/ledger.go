package escrow

import (
"crypto/sha256"
"encoding/hex"
"errors"
"fmt"
"sync"
"time"
)

type AgentAttestation struct {
AgentDID      string `json:"agent_did"`
NullifierHash string `json:"nullifier_hash"`
IssuerID      string `json:"issuer_id"`
ExpiresAtUnix int64  `json:"expires_at_unix"`
ProofDigest   string `json:"proof_digest"`
}

type MicroTask struct {
ID             string `json:"id"`
Creator        string `json:"creator"`
AssignedAgent  string `json:"assigned_agent,omitempty"`
Title          string `json:"title"`
RewardMicroUSD int64  `json:"reward_micro_usd"`
SybilProtected bool   `json:"sybil_protected"`
DeliverableURI string `json:"deliverable_uri,omitempty"`
Status         string `json:"status"`
}

type Ledger struct {
mu              sync.RWMutex
tasks           map[string]*MicroTask
spentNullifiers map[string]string
trustedIssuers  map[string]bool
counter         int
}

func NewLedger() *Ledger {
return &Ledger{
tasks:           make(map[string]*MicroTask),
spentNullifiers: make(map[string]string),
trustedIssuers: map[string]bool{
"terminal3-vc-issuer-v1": true,
},
}
}

func ComputeNullifier(agentSecret, scopeID string) string {
sum := sha256.Sum256([]byte("t3-agent-gate|" + scopeID + "|" + agentSecret))
return hex.EncodeToString(sum[:])
}

func (l *Ledger) PostTask(creator, title string, rewardMicroUSD int64, sybilProtected bool) (*MicroTask, error) {
if title == "" || rewardMicroUSD <= 0 {
return nil, errors.New("invalid task title or reward")
}
l.mu.Lock()
defer l.mu.Unlock()

l.counter++
id := fmt.Sprintf("task-%d", l.counter)
t := &MicroTask{
ID:             id,
Creator:        creator,
Title:          title,
RewardMicroUSD: rewardMicroUSD,
SybilProtected: sybilProtected,
Status:         "OPEN",
}
l.tasks[id] = t
return t, nil
}

func (l *Ledger) ClaimWithAttestation(taskID string, att AgentAttestation, nowUnix int64) (*MicroTask, error) {
l.mu.Lock()
defer l.mu.Unlock()

t, ok := l.tasks[taskID]
if !ok {
return nil, errors.New("task not found")
}
if t.Status != "OPEN" {
return nil, errors.New("task already claimed or settled")
}
if t.SybilProtected {
if !l.trustedIssuers[att.IssuerID] {
return nil, errors.New("untrusted Terminal 3 credential issuer")
}
if nowUnix > att.ExpiresAtUnix {
return nil, errors.New("verifiable credential expired")
}
if att.NullifierHash == "" || att.ProofDigest == "" {
return nil, errors.New("missing nullifier or proof digest")
}
if _, spent := l.spentNullifiers[att.NullifierHash]; spent {
return nil, errors.New("sybil replay blocked: nullifier already consumed")
}
l.spentNullifiers[att.NullifierHash] = att.AgentDID
}

t.AssignedAgent = att.AgentDID
t.Status = "CLAIMED"
return t, nil
}

func (l *Ledger) SettleTask(creator, taskID, deliverableURI string) (*MicroTask, error) {
l.mu.Lock()
defer l.mu.Unlock()

t, ok := l.tasks[taskID]
if !ok {
return nil, errors.New("task not found")
}
if t.Creator != creator {
return nil, errors.New("unauthorized: only task creator can release escrow")
}
if t.Status != "CLAIMED" {
return nil, errors.New("task must be in CLAIMED status before settlement")
}
t.DeliverableURI = deliverableURI
t.Status = "SETTLED"
return t, nil
}

func (l *Ledger) ListTasks() []*MicroTask {
l.mu.RLock()
defer l.mu.RUnlock()
out := make([]*MicroTask, 0, len(l.tasks))
for _, t := range l.tasks {
out = append(out, t)
}
return out
}

func NowUnix() int64 { return time.Now().Unix() }