import fs from "node:fs";
import {
  T3nClient,
  TenantClient,
  setEnvironment,
  loadWasmComponent,
  resolveTrustAnchor,
  eth_get_address,
  metamask_sign,
  createEthAuthInput,
  toBaseUnits,
  discoverWhoami,
  getNodeUrl,
} from "@terminal3/t3n-sdk";

setEnvironment("testnet");
const T3N_API_KEY = process.env.T3N_API_KEY!;
if (!T3N_API_KEY) throw new Error("Missing T3N_API_KEY in .env");

const wasmComponent = await loadWasmComponent();
const trustAnchor = await resolveTrustAnchor("testnet");
const address = eth_get_address(T3N_API_KEY);

const t3n = new T3nClient({
  trustAnchor,
  wasmComponent,
  handlers: {
    EthSign: metamask_sign(address, undefined, T3N_API_KEY),
  },
});

await t3n.handshake();
const authDid = await t3n.authenticate(createEthAuthInput(address));
const tenantDid = authDid.value;

const tenant = new TenantClient({ t3n, tenantDid });
const initialUsage = await tenant.token.getUsage();
console.log("Tenant DID:", tenantDid);
console.log("Initial Balance & Usage:", JSON.stringify(initialUsage));

// 1. Reuse existing organisation if present, otherwise create once
let orgDid = process.env.ORG_DID || "";
if (!orgDid) {
  const existing = await t3n.myOrgs();
  if (existing && existing.length > 0) {
    orgDid = existing[0].value;
    console.log("Reusing existing Org DID:", orgDid);
  } else {
    const created = await t3n.createOrganisation("Terminal3-Agent-Escrow-Org");
    orgDid = created.value;
    console.log("Created new Org DID:", orgDid);
  }
  fs.appendFileSync(".env", `\nORG_DID=${orgDid}\n`);
}

// 2. Provision 5 distinct Agent DIDs & fund each from personal balance
const agentNames = [
  "escrow-verifier-1",
  "escrow-verifier-2",
  "escrow-verifier-3",
  "escrow-verifier-4",
  "escrow-verifier-5",
];

const mintedAgents: { name: string; did: string; apiKey: string; keyId: string }[] = [];

for (const name of agentNames) {
  try {
    const res = await t3n.createAgent(orgDid, name);
    const aDid = res.agentDid.value;
    mintedAgents.push({ name, did: aDid, apiKey: res.apiKey, keyId: res.keyId });
    console.log(`Minted ${name}: ${aDid} (keyId=${res.keyId})`);

    // Fund each unique agent DID with 100 credits (converted to base units)
    const fundRes = await t3n.fundAgent(aDid, Number(toBaseUnits(100)), {
      note: `Seed escrow agent ${name}`,
    });
    console.log(`  -> Funded ${aDid} (seqNo=${fundRes.seqNo})`);
  } catch (err: any) {
    console.error(`Error on ${name}:`, err?.reason || err?.message || err);
  }
}

if (mintedAgents.length > 0 && !process.env.AGENT_DID) {
  fs.appendFileSync(".env", `AGENT_DID=${mintedAgents[0].did}\n`);
  fs.appendFileSync(".env", `AGENT_API_KEY=${mintedAgents[0].apiKey}\n`);
}

// 3. Authenticate each unique Agent DID via discoverWhoami to record multi-DID network activity
const ta: any = trustAnchor; const baseUrl = ta?.url || ta?.nodeUrl || ta?.endpoint || getNodeUrl(ta?.did || ta?.nodeDid || "");
for (const a of mintedAgents) {
  try {
    const whoami = await discoverWhoami(baseUrl, { apiKey: a.apiKey });
    console.log(`Verified Agent Whoami (${a.name}):`, JSON.stringify(whoami));
  } catch (err: any) {
    console.error(`Whoami check for ${a.name}:`, err?.reason || err?.message || err);
  }
}

// 4. Inspect org activity log & final token balance
const activity = await t3n.getActivityLog({ limit: 10 });
console.log("Org Activity Log Count:", activity.entries?.length ?? 0);

const finalUsage = await tenant.token.getUsage();
console.log("Final Balance & Usage:", JSON.stringify(finalUsage));


