# FTB Expansion - Development Plan

**Status:** v1.0 draft, 12 November 2026.
**Reads with:** `EXPANSION_ARCHITECTURE.md` (the shape this builds), `docs/governance/ftb-expansion-ballots.md` (the mandates), `docs/launch-mainnet/ftb-expansion-sequence.md` (the phases), `docs/security/GOV_RENOUNCE_MILESTONE.md` (the Phase 0 gate), `docs/governance/GOVERNANCE.md` (the eight-step lifecycle).
**The rule above all:** one step at a time (one command, verify, next), never a batch dump; every step scored against the DEX Constitution so it only moves toward ten.

## 1. Where we stand (the starting line)

The four mandates are live on MainNet as ballots 004-007. A passed ballot is a direction and a set of binding guardrails; it is not a funded build. Each module still needs, under the eight-step lifecycle, a funded spec, a bounty, the in-house adversarial review (IAR), a testnet soak, and treasury funding released in tranches against a byte-reproducible NEF hash.

**Phase 0 is not yet closed.** The public core is keyless, but the governance and earn stack is still owner-held and sealed (dark on the site) pending its own review, soak, and renounce. Phase 0 - the governance renounce - is the precondition the whole plan hangs on, and it is the current critical-path item. Module 2 cannot begin until it is done; Modules 1 and 4 can be specced and built in parallel but must not reach mainnet before the anchor is renounced, because adding surface before FTB-N3 is renounced spends credibility not yet banked.

**Update 2026-12-16.** Phase 0 has advanced to **gate 3** (TestNet soak): gate 1 (build conformance) and gate 2 (the governance-stack IAR plus the treasury/bondvault `RenounceOwnership`) are signed off; the de-keyed stack now awaits the TestNet soak (`../deploy-runbooks/ftb-gov-renounce-gate3-soak.md`). Module 1's HTLC primitive is already **built and proven on both testnets** (`neox/TESTNET_DEPLOYMENTS.md`). A new governance-infrastructure workstream — the **commandments living ledger** (`../governance/ftb-commandments-living-ledger.md`) — records every passed vote on-chain and keyless, continuing the sealed genesis charter; the four expansion mandates become commandments 4–7 once it ships.

## 2. The dependency graph

```
Phase 0  -  Governance renounce (FtbGov ownerless)   [current critical path]
    |
    +----------------------------+-----------------------------+
    |                            |                             |
 Module 1                     Module 2                         (both need Phase 0 clean
 Neo X + HTLC link            Prediction markets                on N3; Module 2 also needs
 builds the HTLC             needs FtbGov renounced             the renounce specifically)
 primitive + EVM             as the ownerless resolver
 footgun discipline               |
    |                             |
 Module 4                      Module 3
 Cross-chain BTC/XMR/ZEC       Perps / options
 extends Module 1's HTLC       needs Module 2's oracle +
 primitive outward            counterparty primitives proven
```

Read it as two chains off one gate: the HTLC chain (Module 1 then Module 4) and the derivatives chain (Module 2 then Module 3), both rooted in Phase 0. The two chains are independent and can run in parallel once Phase 0 is clean; within each chain the order is fixed.

## 3. The gates (each a hard precondition, verified before the next step)

| Gate | Opens | Verified by |
|---|---|---|
| **G0** | Phase 0: FTB-N3 core renounced, governance stack renounced, IAR clean, ownerless meter green | On-chain: no reachable admin key; `GOV_RENOUNCE_MILESTONE.md` closed; `KEYLESS_ATTESTATION.md` updated |
| **G1** | Module 1 to mainnet | EVM footgun families eliminated or ring-fenced and re-IAR'd; Model 2 parity with N3; HTLC link live; no bridge in the design; P1 cap declared |
| **G2** | Module 2 to mainnet | G0 done (FtbGov ownerless); create / trade / propose / vote / settle / void all exercised on testnet through real governance proposals; complete-set invariant fuzzed; IAR clean |
| **G3** | Module 3 to mainnet | Module 2 live; oracle shown to have no reporter key; isolated risk demonstrated (no socialized loss); economic invariants fuzzed; IAR clean |
| **G4** | Module 4 to mainnet | Module 1's HTLC proven; atomic swaps to BTC and ZEC non-custodial on testnet (Monero when its adaptor-sig design is proven and IAR'd); no custody anywhere |

No gate is waived by a passed ballot. Every module is re-ratified at deployment against the exact reviewed build; the Scoring Gate re-runs, and a regression auto-declines.

## 4. The per-module build, step by step

Each module runs the same eight-step lifecycle; what differs is scope and the hard sub-problems.

### 4.1 Module 1 - Neo X + HTLC link
1. **Spec** the EVM core (AMM, lend, gov, migrator) to the Bibles, plus the HTLC pair (N3 contract + Neo X Solidity contract). Separate and earlier: the FTBx supply-origin ratification (recommended snapshot-and-claim migrator), which is its own ballot, not part of the build.
2. **Build and unit-test** the Solidity core and the two HTLC contracts; build the reference solver and CLI for the coordination layer (permissionless, replaceable).
3. **IAR pass** focused on the reopened EVM footgun families (first-depositor inflation, token-standard quirks, unlimited approvals, reentrancy) and the timelock-ladder enforcement in clients.
4. **Testnet soak** on Neo X testnet and N3 testnet: full swap lifecycle, every abort and refund path, fee-market and congestion behavior.
5. **Mainnet** under a bootstrap key frozen or renounced after wiring; community-seeded liquidity, no dev LP; re-ratify.
   - *Hard parts:* the EVM rewrite is a fresh audit, not a port; the solver and coordination layer and the watchtower/refund UX; keeping N3 the anchor so "extend to Neo X" never becomes "depend on Neo X."

### 4.2 Module 2 - Prediction markets  *(blocked by G0)*
1. **Spec** the factory, the per-market complete-set and CP-pool contract, and the FtbGov resolution seam (resolution-as-proposal, recompute, replay-guard, void path).
2. **Build and unit-test**; fuzz the complete-set invariant (one YES plus one NO equals one collateral) and the void and refund accounting.
3. **IAR pass** on resolution integrity (no payout without a passed, replay-guarded tally) and capture bounds (quorum floor, supermajority, void fallback).
4. **Testnet soak** exercising create / trade / propose / vote / settle AND void through real governance proposals end to end.
5. **Mainnet**, immutable factory, re-ratify.
   - *Hard parts:* the resolution seam into live governance; making the void path the guaranteed outcome of any stuck or captured vote; keeping markets solvent by construction.

### 4.3 Module 3 - Perps / options  *(blocked by Module 2)*
1. **Spec** the reporter-keyless oracle adapter (TWAP and/or median-quorum), the isolated capped position model, and the counterparty module (pool-with-caps or peer-to-peer).
2. **Build and unit-test**; fuzz funding, settlement, and liquidation math and the per-position caps.
3. **IAR pass** proving no reporter key, no shared vault, no socialized loss; oracle manipulation cost and staleness bounds.
4. **Testnet soak** with isolated liquidations demonstrated and the oracle shown keyless.
5. **Mainnet**, re-ratify.
   - *Hard parts:* the oracle (manipulation-resistant and keyless at once) and the counterparty (isolated risk without a pooled book) are the ownerless-unfriendly cores; they are solved, not centralized.

### 4.4 Module 4 - Cross-chain BTC/XMR/ZEC  *(blocked by Module 1)*
1. **Spec** the BTC and ZEC HTLC adapters (P2WSH/Taproot) reusing the FASP settlement and coordination split; flag Monero's adaptor-signature leg as a research sub-problem.
2. **Build and unit-test** the BTC and ZEC adapters and extend the reference solver to the new legs.
3. **IAR pass** on non-custody (no TSS/multisig/vault holds a foreign asset), atomicity, fee-market sniping, and the ladder across heterogeneous confirmation times.
4. **Testnet soak**: non-custodial atomic swaps to BTC and ZEC on testnet; Monero only once its non-custodial adaptor-sig design is proven and IAR'd.
5. **Mainnet**, re-ratify; Monero ships separately when ready.
   - *Hard parts:* Monero's scriptless swap; Bitcoin fee-market handling (RBF/CPFP) in the refund path; solver liveness and watchtowers across chains with no shared relay.

## 5. Sequencing recommendation

1. **Close Phase 0 first** (the governance renounce). It is the gate for Module 2 and the credibility precondition for shipping any new surface. It is the single highest-leverage item; everything waits on it to reach mainnet.
2. **In parallel with Phase 0 testnet work, spec and build Module 1** (Neo X + HTLC). It is the near-term reach play and it builds the HTLC primitive the cross-chain module later reuses, so it is the right first investment of dev effort. It does not reach mainnet before G0, but its build and testnet soak can proceed.
3. **The moment G0 closes, start Module 2** (prediction markets) - the model's highest-survival product (31.7%) and the one that uses the ownerless oracle FTB uniquely owns.
4. **Then run the two chains in parallel:** Module 4 behind Module 1's HTLC, Module 3 behind Module 2's oracle and counterparty. The registry holds many modules; the treasury funds them in tranches; two independent dev tracks is fine.

**Venue.** Per the sequence, Neo X's composability and user base likely make it the better first venue for the derivatives suite (Modules 2 and 3) than N3; the permanent home for the full suite is Libration Zero. Build the primitives portable to Libration Zero from the start; do not hardcode a home.

## 6. Risk register and open design questions

Named in the open, to resolve in each module's spec phase:

- **The governance renounce (G0)** is the critical path and the hardest dependency. Until it closes, Module 2 cannot start and nothing reaches mainnet. Treat its review, soak, and renounce as the top priority.
- **Monero's non-custodial leg** (adaptor signatures, scriptless HTLC) is a flagged research sub-problem. It must not hold up BTC and ZEC; it ships only when proven and IAR'd.
- **The perps oracle and counterparty** (a keyless and manipulation-resistant oracle; isolated risk without a pooled book) are the two ownerless-unfriendly cores; they are the reason Module 3 follows Module 2 rather than leading.
- **The FTBx supply-origin** on Neo X is a separate ratification, not part of Module 1's build mandate; it must never double-count the N3 claim. Resolve it as its own ballot before any FTBx issuance.
- **The HTLC coordination and solver layer** (permissionless intents, reputation from on-chain history, watchtowers, refund UX under fee spikes) is replaceable by design but is real engineering; the settlement layer carries all safety, so a weak coordination layer costs liveness, never funds.
- **EVM footgun re-opening** on Neo X (share inflation, approvals, reentrancy, token-standard) must be ring-fenced and re-IAR'd; a rewrite is not a port.

## 7. The discipline that carries through

Every module: byte-reproducible build, IAR committed to the repo, full-cycle testnet soak, treasury funding in tranches against the reviewed NEF hash, re-ratified at deployment, every Invariant held, every axis scored, no home claiming a score it has not earned on-chain, every inherited ceiling declared. HTLC, non-custodial, is the only connective tissue in every phase. The sequence is the path to ten; Libration Zero is where ten lives.

---
*FTB Expansion development plan v1.0. Governed by the DEX Constitution. Execution follows the one-step-at-a-time build rule.*
