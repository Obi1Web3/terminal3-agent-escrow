package escrow

import "testing"

func TestSybilProtectedAgentEscrowLifecycle(t *testing.T) {
ledger := NewLedger()
task1, err := ledger.PostTask("did:t3:sponsor1", "Verify Solana Liquidity Pool", 25000000, true)
if err != nil {
t.Fatalf("PostTask failed: %v", err)
}

nullifier := ComputeNullifier("agent-private-seed-001", "global-bounty-pool")
att := AgentAttestation{
AgentDID:      "did:t3:agent-alpha",
NullifierHash: nullifier,
IssuerID:      "terminal3-vc-issuer-v1",
ExpiresAtUnix: 2000000000,
ProofDigest:   "zk_vc_proof_valid",
}

if _, err := ledger.ClaimWithAttestation(task1.ID, att, 1700000000); err != nil {
t.Fatalf("valid claim failed: %v", err)
}

task2, _ := ledger.PostTask("did:t3:sponsor1", "Second Protected Task", 25000000, true)
cloneAtt := att
cloneAtt.AgentDID = "did:t3:agent-sybil-clone"
if _, err := ledger.ClaimWithAttestation(task2.ID, cloneAtt, 1700000005); err == nil {
t.Fatalf("expected Sybil replay error, got nil")
}

settled, err := ledger.SettleTask("did:t3:sponsor1", task1.ID, "https://github.io")
if err != nil || settled.Status != "SETTLED" {
t.Fatalf("expected SETTLED status, got %v (err=%v)", settled, err)
}
}