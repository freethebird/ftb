# FTB — Commandments 4–7 and the Living Ledger (keyless v2)

**Status:** design + compliance delivery plan, 2026-12-16.
**Reads with:** `contracts/ftb_commandments/` (genesis), `contracts/ballot/` (tally-only), `contracts/registry/`, `docs/governance/ftb-expansion-ballots.md`, `docs/governance/ftb-expansion-ballots-mainnet-deployed.md`.
**Mandate:** enshrine the four passed expansion ballots as commandments 4–7 (total 7), keyless, and set the pattern for "every passed vote becomes a commandment."

## 1. Why a second instrument

Genesis `FtbCommandments` (MainNet `0x5d89ea32…`, TestNet `0xe473a0ce…`) is sealed at three and renounced — carved in stone by design, so the canon cannot grow by reopening it. A record that adds 4 onward needs a second instrument, and the one hard constraint is that it must stay **keyless**: FTB is mid-renounce to a no-reachable-admin-key end state, so a standing "scribe" key to keep inking would reintroduce exactly the key the renounce is eliminating. The authority must be the vote itself, never an owner.

## 2. The interface reality (the correction)

The ballot contract (`contracts/ballot`) is **tally-only**: `Tally(option)`, `NumOptions()`, `EndBlock()`, `Root()`, `Voted()`. There is no on-chain `Passed`, no winner, and no question/option text. The four mandate ballots are standalone contracts (the hash is the id), posted via `cmd/ballotswap` + the front-end config — **not** through the registry's bonded proposal board — so there is no `registry.Proposal(id)` meta to read for them. This dictates the design:

- **Passed** is computed, not read: window closed (`height > EndBlock`) AND the 2/3-of-cast supermajority on the live tallies. (All four closed with Approve = 100% of cast, Reject/Abstain 0 — they pass unambiguously; the contract still implements the general rule.)
- **Winner** = the max-tally option.
- **Human text** (question, option labels, ratified wording) is not on-chain — exactly as for genesis, where the ink tool carried it as curated data. The ledger carries it the same way: curated once, immutable at deploy.
- **Legitimacy** (impostor-proofing) cannot come from a registry membership these ballots do not have; it comes from a **deploy-time pinned set** of the exact ballot hashes plus a check that each ballot's `Root()` is the canonical FTB electorate root.

## 3. The v2 contract — keyless, deploy-pinned, live-verified

Mirrors the genesis record shape and curation, minus the owner.

**`_deploy(entries, electorateRoot, startCount)`** — immutable at deploy, no owner stored:
- `entries` — the curated batch; per entry `{ballotHash, question, optionLabels, ratified}`. For 4–7, the four expansion ballots.
- `electorateRoot` — the canonical R6 snapshot root `0x235e7118…75b4` (defense-in-depth legitimacy check).
- `startCount = 3` → the first ink is commandment 4; on-chain number == canonical number.
Keyless from the first block (no owner → nothing to renounce).

**`Ink(i int)`** — permissionless caller:
1. Entry `i` must be in the deploy-pinned set (impostor-proof: only the curated ballots are inkable).
2. Read that ballot — `Tally(1..NumOptions)`, `EndBlock()`, `Root()`; require `Root() == electorateRoot`, `height > EndBlock` (closed), and Approve is the 2/3-of-cast supermajority (passed) — all recomputed live, never a flag.
3. Consumed-guard: entry `i` not already inked.
4. Write commandment `count+1` = `{number, question, optionLabels, sourceBallot=ballotHash, tallies(live), winner, ratified, inkedHeight, inkedTime}`; bump count; consume; emit `Inked`.
No owner anywhere; the authority is the pinned curation plus the live on-chain tally. Anyone may trigger the four inks once the ballots are closed and passed (they are).

**`Commandment(n)` / `Count()`** — reads, same shape as genesis.

## 4. Numbering

`startCount = 3` → inks are 4, 5, 6, 7; on-chain number == canonical number across both instruments. The front end composes genesis (1–3) + ledger (4–7) as one numbered wall.

## 5. "Every vote becomes a commandment" — the extensibility fork (decide when needed)

The deploy-pinned batch delivers 4–7 now. To grow the canon with *every future* passed vote, the pinned set must become extensible, and the legitimacy source is the one real decision (because the ballot is tally-only):
- **(a) Registry-gated** — future mandate ballots are posted through the registry's bonded proposal board, and the ledger inks any board proposal whose ballot closed and passed. Trustless, but requires routing mandates through the board (these four were not).
- **(b) Gov-authorized** — inking a new commandment is itself a passed FtbGov action (`requireGov` + subject match), exactly like treasury/bondvault: fully keyless and impostor-proof, at the cost of one governance step per commandment or per batch.
Both stay keyless. Neither is needed to ship 4–7; decide it when the fifth post-genesis vote arrives.

## 6. Where it sits — NOT gated on the renounce

The ledger reads already-passed, immutable ballots and is keyless by construction, so it does **not** wait on Phase 0 (the renounce). It is a clean near-term track of its own. It still runs the full lifecycle — this is MainNet constitutional code and the Constitution admits no shortcut.

## 7. Delivery plan for commandments 4–7 (compliance)

Pinned targets (MainNet, electorate root `0x235e7118608baf1880ef0fd50ed291900cbff26f6447725765403f85da1e75b4`, 3 options Approve/Reject/Abstain):

| commandment | ballot | hash | endBlock |
|---|---|---|---|
| 4 | Neo X native + N3↔NeoX HTLC link | `0x5f1c2d33a12e22e60fe4973fbd864c39f1c7f1fc` | 15102030 |
| 5 | Ownerless prediction markets | `0x0fc842913762ae7f3eeffe04962de843358fef0d` | 15102060 |
| 6 | Ownerless perps / options | `0xa05e901f43c03d6dd2a91f96a13bade9777432e3` | 15102063 |
| 7 | Non-custodial cross-chain (BTC/XMR/ZEC) HTLC | `0x1729499377d61a619e01a11615b130ee39a8621c` | 15102066 |

Lifecycle — one step at a time, each gate verified before the next:
1. **Spec** — this document.
2. **Build + unit-test** *(my hands, in the repo)* — write `contracts/ftb_commandments_v2/` (the deploy-pinned, live-verified, keyless design in §3) + `.yml` manifest + neotest suite: ink each entry 4–7; reject a non-pinned ballot; reject a wrong electorate root; reject before close; reject a not-passed tally; reject a double-ink; confirm numbers 4–7 and that each record decodes. Add to `scripts/nef_determinism.sh`; `make conformance` green; record the NEF.
3. **IAR** — adversarial on the invariants (non-pinned rejected, wrong root rejected, not-closed/not-passed rejected, double-ink blocked, number cannot skip, record independently re-derivable from the bound ballot). Recorded in the repo as with gate 2.
4. **TestNet rehearsal** — deploy v2 against TestNet ballot fixtures, ink, read back, confirm every reject path. The renounce's two-week soak clock does not apply (this contract is small, independent, and reads immutable inputs); a clean functional rehearsal plus the IAR is its soak-equivalent — recommend a short fixed window, your call.
5. **MainNet** *(your keys)* — deploy v2 with the four pinned entries + `startCount = 3`; trigger the four `Ink` calls; read back `Count() == 7` and `Commandment(4..7)`; wire `web/js/mod-commandments.js` to read genesis (1–3) + v2 (4–7) as one wall; publish via `ftb-deploy-from-git.sh`.

Division of labor: I write, test, IAR, and rehearse (steps 1–4, all in-repo and on TestNet); the **MainNet deploy and the four inks are your keys** — I prepare the exact commands and verify the read-back, and never deploy to MainNet or hold a key.

---
*Commandments 4–7 delivery + living-ledger design v2. Genesis stays sealed; 4–7 are carved keyless; the growing ledger is a decided extensibility step, not a prerequisite.*

## Deployed — MainNet, 2026-12-16

`FtbCommandmentsV2` deployed and the four inks landed; keyless and immutable, no owner stored.
- contract: `0xd6e237f32a96329e05102b2317382a10e4cab97e` (deployer `NbqbDM5mc3geMfmuq4ygbQjZHqbNKoiLRe`, the ballots' deployer)
- deploy tx: `0xe21df6ca2cdc9f3b11e28427338d706d6735cbc796d79594a36b52e3f14a0578`
- ink 4 (Neo X): `0x870fb194074516bfed0d2e83abce41e15f75f48b4be794515bc8df4a4db3cd1d`
- ink 5 (prediction markets): `0x3dc19545e938f2c8ee9aad00e53fd058b5ac1895c2de9fabc9ae49bd130ec9e8`
- ink 6 (perps/options): `0x020026d403d67acaef04a503909c9b4332cbf48423f5398f46351d08957b91ac`
- ink 7 (cross-chain): `0xf6739e6c60b44dad6800fbf0a4227fb0eae2fd11a88c2adc1927b219e2c17b02`
- verified on-chain: `Count() == 7`; `commandment(4)` decodes with winner = Approve.
- canon: genesis 1-3 (`0x5d89ea321f6c0db71bcc91287c4f9fed8db59f6c`) + ledger 4-7 (`0xd6e237f32a96329e05102b2317382a10e4cab97e`). Front end reads both (web/js/mod-commandments.js, web/config.mainnet.js).
