# FTB — Commandments v2 (living ledger): in-house adversarial review

**Status:** IAR, 2026-12-16. Reviews `contracts/ftb_commandments_v2/` at commit `9f2ad8a`.
**Model:** ownerless protocol — no external audit (Decision 7). The safety net is this in-house adversarial review, the byte-reproducible build, the neotest suite, a TestNet rehearsal, and public on-chain verifiability.
**Reads with:** `ftb-commandments-living-ledger.md` (spec), `contracts/ftb_commandments/` (genesis), `contracts/ballot/` (the tally-only ballot it reads).

## Scope
The whole contract: `_deploy` (deploy-pinned, immutable), `Ink` (keyless, live-recompute), and the reads. Conformance is green (fmt / vet / build / test / -race / vuln / deepcheck: staticcheck+gosec+deadcode clean). The review asks, per invariant, how an adversary breaks it.

## Invariants — probed, and the outcome
1. **Keyless / immutable.** No owner is stored; no `management` import; no `update` method; `_deploy` no-ops on `isUpdate`. The manifest permits only the four ballot reads. No admin key, no upgrade path, nothing to renounce. **SOUND.**
2. **Pinned-only / impostor-proof.** `Ink(i)` bounds `i` to the deploy-pinned set and reads the ballot hash from immutable storage; it cannot be pointed at an arbitrary ballot. Contract hashes are deterministic, so a pinned hash cannot be squatted. Defense-in-depth: `ballot.root()` must equal the pinned electorate root. **SOUND.**
3. **Passed is recomputed, never trusted.** Window-closed (`CurrentIndex() > endBlock`) plus a live 2/3-of-cast supermajority on the ballot's own tallies. `cast == 0` is guarded (an empty ballot cannot satisfy `0 >= 0`). A tie at the max cannot pass (two equal maxima are each below 2/3). neo-go BigInteger math → no overflow on `winTally*3` / `cast*2`. **SOUND.**
4. **Replay / double-ink.** `prefixDone+i` consumed-guard; each entry inks exactly once. **SOUND.**
5. **Sequential numbering.** `number = count+1`, bounded 1..255, byte-keyed; `startCount` seeds continuation of the canon. **SOUND within the contract** (cross-instrument numbering is F1 below).
6. **Re-derivability.** The record binds `sourceBallot` + the live tallies + winner; anyone re-calls `ballot.tally()` to verify. Matches the genesis trust model. **SOUND.**
7. **Cross-call safety.** Every ballot call is `ReadOnly` — the ballot cannot mutate state or re-enter. The pinned ballots are the real, immutable `ballot.go` with no callbacks. **SOUND.**

No code defect found; the contract's on-chain guarantees hold.

## Findings — deploy-time invariants the contract cannot self-enforce
Curation/confirmation items for the MainNet deploy, not code bugs. The contract verifies the NUMBERS on-chain; the rest is curation, immutable once deployed (identical to how genesis was inked).

- **F1 — startCount must be 3.** The contract can't read genesis's `Count()`. A wrong `startCount` mis-numbers the ledger (collision or gap vs genesis 1–3). Mitigation: set 3 at deploy; assert genesis `Count()==3` and v2 `Count()==7` after the four inks.
- **F2 — distinct ballot hashes.** No cross-entry dedupe; two entries pinning one ballot would ink it twice. Mitigation: pin the four distinct mandate hashes from `ftb-expansion-ballots-mainnet-deployed.md`.
- **F3 — curated text is trusted at deploy and immutable.** `question` / `options` / `ratified` are curator-supplied; only tally/winner/root are chain-verified. Mitigation: review the pinned text against the mandate motions before deploy — it must be right the first time (no owner to correct it).
- **F4 — abstain in the pass base (CONFIRM).** `cast` includes abstain, so the 2/3 rule reads "of all weight cast, abstain included." All four mandates were Approve = 100% (Reject/Abstain 0), so they pass under any reading; this only changes the *general* rule. Confirm it matches FTB's declared pass; if abstain is excluded, sum only the decisive options (a one-line change).
- **F5 — endBlock sanity (note).** Window-closed trusts the ballot's `endBlock`; an unset (0) endBlock would read closed at any height. The four pinned ballots carry real endBlocks (15102030+); noted for the extensibility path only.

## Exit criteria
- **TestNet rehearsal:** a genuinely-passed fixture ballot inks with the correct number/fields; not-closed, not-passed, root-mismatch, double-ink, and out-of-range all revert. (All five are in the neotest suite; the rehearsal re-runs them over real block timing.)
- **MainNet deploy:** genesis `Count()==3` confirmed; deploy with `startCount=3`, the four distinct pinned hashes, the canonical root, and text reviewed per F3; after the four inks, `Count()==7` and `Commandment(4..7)` decode with winner = Approve and tallies matching each live ballot.

## Outcome
**SOUND.** No defect. The five findings are deploy-time curation/confirmation items, carried into the deploy checklist. Clears to the TestNet rehearsal, pending the F4 confirmation and the F3 text review.
