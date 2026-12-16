# FTB — Phase 0 Governance Renounce: IAR Scope (Pass 4 — the de-keying)

**Status:** scope / review plan for Phase 0 gate 2 (the in-house adversarial review)
**Created:** 2026-12-15
**Builds on:** `ftb-governance-contracts-iar-pass3.md` (the correctness audit of all 10 contracts; risk Classes A–D)
**Governed by:** `ftb-gov-renounce-milestone.md` · the DEX Constitution

---

## Why this pass exists

Pass 3 established that FTB's math and cryptography are tight (no mint bug, no accounting drain, no Merkle forgery, no reentrancy, no overflow) and that the entire residual risk surface is four fixable classes: **A** un-renounced upgrade keys, **B** oracle trust, **C** committee fund-control not bound to an on-chain vote, **D** two unprivileged logic bugs. The Phase 0 renounce — standing up `FtbGov` as the executor, de-keying `treasury`/`bondvault`/`dividends`, and renouncing the remaining owner keys — is the structural fix for Classes A and C, and the remediation deltas pass 3 listed are the fix for Class D.

So this review is **not** a fresh correctness audit. It is two things:
1. **Regression verification** — confirm, line by line, that every pass-3 CRITICAL/HIGH is actually closed in the code being frozen.
2. **New-surface review** — adversarially review `FtbGov`, which post-dates pass 3 and is the single contract whose renounce is irreversible.

Keyless is unfixable. A finding missed here is permanent, so the bar is: every item below is either backed by a passing regression/adversarial test, or has a documented, code-level rejection.

**Scope (the de-keyed set):** `FtbGov` (new executor), `FtbDividends`, `FtbTreasury`, `FtbBondVault`. `ballot` is in scope only as the tally source `FtbGov` must bind to.

---

## A. Regression: verify each pass-3 finding is closed

| ID | Pass-3 finding | What to verify is now true | Must be backed by |
|----|----------------|----------------------------|-------------------|
| D-1 | `dividends` full-custody upgrade key, no timelock | The self-timelocked upgrade path (`ProposeUpgrade`/`ApplyUpgrade`/`PendingUpgradeEta`/`CancelUpgrade`) is correct *before* renounce (no early apply, no re-propose reset, eta enforced), and `RenounceOwnership` drops it permanently | timelock + renounce tests |
| D-2 | `dividends` JIT/flash-stake drains the swept reserve | The 5760-block stake lock (`UnlockHeightOf`/`Unstake`) blocks stake→`SweepDividends`→`Claim`→`Unstake` in one script; `lend.SweepDividends` is gated/snapshotted or the lock defuses it | the "D-2 JIT-stake fix" test |
| BV-01 | `bondvault` first-payer refund-address hijack (unprivileged) | The refund `project` target is a governance-authorized / **fixed refund target**, never first-payer; a top-up cannot change it; front-run listing cannot capture it | hijack-attempt test |
| BV-02 | `bondvault` `Slash`-to-arbitrary on bare `requireCommittee` | `Slash`/`Delist` require a passed `FtbGov` result on-chain (not comment-only); the **slash sink is fixed**, not caller-chosen | on-chain ballot-gate test |
| T1 | `treasury` committee self-deal voids the audit gate | Treasury fund actions route through `passed(govID)` into the single bound `FtbGov`, not a bare `requireCommittee`; if the escrow path remains, auditor∉{committee,dev} and a non-zero soak floor are enforced on-chain | self-deal-attempt test |
| T2 | `treasury` cosmetic attestation | `Attest` binds the NEF hash to the published/bound value, not just `len==32` | attest-mismatch test |
| A-residue | Class A upgrade keys (`ftb_token`, `lend`, `amm-flamingo`) | Posture recorded: renounced, timelocked, or explicitly out-of-scope-and-tracked for this renounce (which covers `FtbGov`+`FtbDividends`); nothing in the de-keyed set re-introduces an owner `Update` | posture note + manifest check |

---

## B. New-surface review: the `FtbGov` executor

The contract that did not exist at pass 3 and whose renounce is one-way.

**Vote math (the core).**
- `Propose(subject, votingPeriod)` snapshots the staked total into `QuorumBase` immutably per proposal; the snapshot is taken at propose and cannot be re-read later.
- `Vote(id, voter, support)` is one-per-address (the `Voted` guard, CEI-correct), applies the correct weight, and rejects once the window is closed (`Close`).
- `Passed(id)` = turnout ≥ 1/6 of `QuorumBase` **and** `Yes` ≥ 2/3 of (`Yes`+`No`) cast. **Verify the exact integer arithmetic at both boundaries** — rounding direction, off-by-one at precisely 1/6 and 2/3, and the zero-cast / zero-stake degenerate cases.
- **Subject integrity:** what `Passed` authorizes equals what was proposed; a subject mismatch between proposal and execution is rejected.
- **Impostor-proofing:** every executor binds the single `FtbGov` address; there is no path by which a different gov address authorizes a treasury/bondvault action.
- **Replay:** a passed proposal is consumed/guarded so the same authorization cannot be executed twice.

**Bind + renounce.**
- `Configure(dividends)` is write-once (`keyOwner`), callable only pre-renounce.
- `RenounceOwnership()` is one-way: `Configure` faults forever after, a second renounce faults, and `OwnershipRenounced` is emitted.

**Adversarial lenses to run:** quorum miss, supermajority miss, replay, impostor executor (wrong gov address), subject mismatch, double-vote, vote-after-close, propose-spam, tally overflow/underflow, and weight manipulation by staking after the snapshot.

---

## C. The de-keying of `treasury` / `bondvault` / `dividends`

- Every state-changing fund method requires `passed(govID)` into the single bound `FtbGov` — **no residual owner / `requireCommittee` / admin path** anywhere in the de-keyed set.
- The hardening set is intact and fixed, not caller-chosen: **fixed slash sink, fixed refund target, soak floor, bound NEF hash**.
- The bind is immutable after renounce: `treasury` and `bondvault` can never be re-bound. This is why the **bind verification is the single most important pre-check** of the whole milestone.

---

## D. Inputs carried from gate 1

- `cs-canon` tracks five `ContractManagement.Update` sites in the vendored Flamingo AMM (Factory, Pair, PairFtbNeo, PairWhiteList, Router). Confirm each is unreachable after freeze (Book II rule 9) — either the admin method is gated to the renounced `FtbGov` or the NEF is frozen with no reachable `Update`.
- Expand `nef_determinism.sh` to double-compile the full renounce set — **`ftb_gov` is currently omitted** — before gate 4, so the frozen bytes are proven reproducible, not a recorded permutation.

---

## E. The renounce sequence (one-way; verify first, renounce second)

1. **Bind verification** — every executor binds the single `FtbGov` address; `treasury`/`bondvault` authority routes only through `passed(govID)`. *Single most important check.*
2. `dividends.renounceOwnership` → verify `proposeUpgrade`/`applyUpgrade` now fault, a second renounce faults, event emitted.
3. `ftb_gov.renounceOwnership` → verify `configure` now faults, a second renounce faults.
4. `treasury` / `bondvault` — no call; confirm their only authority path is `passed(govID)` into the now-immutable `FtbGov`.

---

## Exit criteria — "IAR passed"

- Every pass-3 CRITICAL/HIGH in section A confirmed closed, line by line, each with a regression test.
- Every `FtbGov` adversarial lens in section B has a passing test or a documented code-level rejection.
- No residual key / committee path anywhere in the de-keyed set (section C).
- The hardening set and both gate-1 inputs (section D) are confirmed.
- Build gate green (gate 1 ✓) and the NEF freeze (gate 4) pin exactly the reviewed bytes.
- Sign-off recorded. The reviewed stack then goes to the ≥2-week TestNet soak (gate 3).

---

*Renounce IAR scope v1.0 — Pass 4 (the de-keying). Builds on pass 3. The core is already keyless; this is the review that lets the governance and earn stack join it, irreversibly.*

---

## Execution findings — Section A (regression verification)

### dividends — D-1 and D-2 both CLOSED (verified 2026-12-15, line-by-line vs `contracts/dividends/dividends.go`)

**D-1 (full-custody upgrade key) — CLOSED.** The bare one-call owner `Update` is gone. Bytecode upgrades go through a two-step self-timelock: `ProposeUpgrade` stamps `eta = height + upgradeDelay` (5760 blocks, ~1 day) and emits `UpgradeProposed`; `ApplyUpgrade` faults if nothing is pending or `height < eta`; `CancelUpgrade` drops a pending proposal. Re-proposing restarts the delay, it cannot shorten it. `RenounceOwnership` deletes any pending upgrade and clears `keyOwner`; afterwards `requireOwner` faults, so Propose/Apply/Configure all fault permanently and a second renounce faults. Timelocked while the owner exists, removed entirely by the renounce.

**D-2 (JIT/flash-stake drain) — CLOSED, two independent defenses.** (1) `minStakeBlocks = 5760`: `Unstake` faults until `height ≥ stakeAt + 5760`, and `stakeIn` sets/re-arms `stakeAt` on every stake-in, so the atomic stake→sweep→claim→unstake is impossible — principal must be committed ~1 day. `Claim` stays ungated (earned dividends claimable anytime); only principal exit waits. (2) Defense-in-depth in `lend.SweepDividends`: a `sweepCooldown` rate-limits the permissionless trigger so its timing can't be weaponized. The exploit degrades to ordinary committed staking.

**Accounting / renounce posture (verified sound).** `distribute`/`settle`/`Claim`/`Unstake` are CEI-correct (state written before the external `transfer`); `accPerShare` is monotonic; floor-division dust rides into later distributions; `OnNEP17Payment` accepts only FTB and rejects a nil (mint) sender. Post-renounce the module is pure permissionless accounting — the end state the milestone wants.

**Review notes (not blockers):**
- Both ~1-day floors (`upgradeDelay`, `minStakeBlocks` = 5760) become **immutable at renounce** (no owner to tune them, and the registry-timelock tuning path the comments cite is also gone once governance is keyless). `upgradeDelay` only matters pre-renounce (renounce removes upgrades entirely); the live permanent concern is `minStakeBlocks` as the forever anti-JIT floor — confirm 5760 is intended as permanent.
- Exit criterion: confirm `dividends_test.go` carries *named* regression tests for the atomic-JIT attempt (must fail on the unstake lock), early `ApplyUpgrade` (must fail on the timelock), and the post-renounce faults. Conformance is green, but the IAR bar is one explicit test per closed finding.

### ftb_gov — executor core SOUND; 2 checks deferred to Section C; 2 design properties to confirm (verified 2026-12-15 vs `contracts/ftb_gov/ftb_gov.go`)

**Vote math — correct and integer-exact.** `Propose` snapshots `totalStaked()` into an immutable per-proposal `base` (panics if base <= 0); `subject` is a fixed 32-byte hash, `votingPeriod` bounded [5760, 2102400]. `Vote` requires `CheckWitness(voter)`, enforces the open window (`< closeAt`), one vote per address (the `Voted` guard), weight = live `stakedOf(voter)` (> 0), tallied into yes/no. `Passed` gates on window-closed, then quorum `cast*6 >= base` (turnout >= 1/6) and supermajority `yes*3 >= cast*2` (YES >= 2/3) — both exact at the boundary (equality passes), no float, Neo-VM BigInteger so `cast*6`/`yes*3` cannot overflow. No funds, no mint.

**Bind + renounce.** `Configure(dividends)` owner-only, write-once. `RenounceOwnership` clears `keyOwner`; afterwards `requireOwner` faults, so `Configure` faults forever, a second renounce faults, and the dividends binding is frozen. One-way. Verified.

**Deferred to Section C (executor side, where authorization is consumed):**
- **Replay guard.** `Passed(id)` is idempotent-true — once a proposal carries it stays true forever; ftb_gov does NOT consume it. The guard against executing one authorization twice must live in the executor. Verify treasury/bondvault mark each govID consumed after acting.
- **Subject integrity + impostor-proofing.** ftb_gov only stores/returns the 32-byte subject. Binding "what passed" to "what runs" is the executor recomputing sha256(action+params) and matching `Subject(id)`; and every executor must bind this SINGLE ftb_gov address. Verify both in treasury/bondvault.

**Design properties to confirm as intended (immutable after renounce — decide now):**
- **Plutocratic quorum base.** Quorum floor is 1/6 of the staked supply *snapshotted at propose*; vote weight is *current* stake. Turnout can exceed the base, and a proposal opened while little is staked faces a correspondingly low quorum bar. With permissionless `Propose` + current-stake weight, a sufficiently capitalized actor can carry a proposal by committing minStakeBlocks-locked (~1 day) capital. Correctly implements the spec, but confirm the trust model (1/6-of-staked-at-propose vs. a total-supply or time-averaged base) — unchangeable after renounce.
- **Vote-then-exit.** A vote's weight is captured at cast time and persists even if the voter unstakes once the ~1-day minStakeBlocks lock elapses, so the capital behind a vote is committed ~1 day, not for the whole window (windows run up to ~1 year). Confirm intended.

### treasury — T1, T2 CLOSED; the 3 ftb_gov-deferred checks all PRESENT & correct; 2 minor notes (verified 2026-12-15 vs `contracts/treasury/treasury.go`)

**T1 (committee self-deal) — CLOSED.** The committee key is gone: `CreateEscrow` and `SetAuditor` both require `requireGov(govID, subject)` — a PASSED FtbGov vote whose subject equals the exact parameters. Separation of duties: `dev != auditor`, and the auditor must already be on the vote-gated vetted set (`SetAuditor` is itself `requireGov`'d). Soak floor `minSoak = 5760` rejects the zero-soak same-block drain; `ClaimB` waits `AttestedAt + soak`. The same-block create→attest→claimA→claimB drain is structurally impossible.

**T2 (cosmetic attest) — CLOSED.** `expectedHash` (32 bytes) is bound at `CreateEscrow` AND is part of the authorizing vote's subject; `Attest` reverts unless `nefHash == expectedHash`. Payment is tied to the exact reviewed bytes.

**Executor-side checks (the three ftb_gov-deferred items) — all PRESENT in `requireGov`:**
- **Replay:** marks `prefixConsumed + govID` after the passed+subject checks; a second use of the same govID faults "already executed", and it is atomic (reverts with the tx on any later panic).
- **Subject integrity:** checks `gov.subject(govID) == sha256(domain-tag + params)` of this exact action; domain-separated per action type; `SubjectFor*` views let proposers compute the subject on-chain.
- **Impostor-proofing:** `govHash()` reads the write-once `keyGov` bound at `Configure` — the single FtbGov; a look-alike cannot forge a pass.

**Immutability / drain surface.** No `management` import → treasury cannot upgrade itself (immutable bytecode). Every FTB-out path is either vote-gated (`CreateEscrow`→`ClaimA`/`ClaimB`, `ReturnExcess`) or returns funds internally (`Cancel`/`FailAudit`→free). `ReturnExcess` can only pay the registry-bound dividends (fail-closed), never an arbitrary address. `ClaimA`/`ClaimB` are dev self-service, CEI-correct.

**Notes (not blockers):**
- **Stale comment (lines 118-120).** `SetAuditor`'s comment says "Committee only" and calls the ballot-binding a future "Tier-3" item, but the code already gates it behind `requireGov` (a passed vote). The comment understates the actual protection — fix it so a reviewer isn't misled.
- **Inert owner.** Treasury keeps a `keyOwner` (deploy owner) whose only gated function is the write-once `Configure` (consumed once bound); there is no `RenounceOwnership` and no `Update`, so the owner is fully inert post-Configure. Confirm the intended keyless posture — either add an explicit renounce (zero `keyOwner`) for a clean keyless-audit story, or document that an inert, powerless owner is acceptable.

### bondvault — BV-01, BV-02 CLOSED; the 3 executor checks PRESENT & correct; same inert-owner note (verified 2026-12-15 vs `contracts/bondvault/bondvault.go`)

**BV-01 (first-payer refund hijack) — CLOSED.** New `stateRegistered`: a listing must be vote-authorized by `RegisterListing` (`requireGov`) BEFORE it can bond, and that call binds the refund target (`project`) up-front. `OnNEP17Payment` refuses an unregistered token (`stateNone`→panic) and never records the payer as anything — the refund target is fixed at registration, so a front-runner can't capture it. One listing per token; closed listings are final.

**BV-02 (slash-to-arbitrary) — CLOSED.** `Slash(govID, token)` is vote-gated and sends the vault half to the PRE-REGISTERED compensation sink (bound at `RegisterListing`, public from registration), never a caller-supplied address — a key could trigger a slash but cannot redirect it. `compensation != project` enforced ("a slash must not refund the rugger").

**Executor-side checks — all PRESENT in `requireGov`** (same shape as treasury): replay (`prefixConsumed + itoa(govID)`, atomic), subject integrity (`gov.subject == sha256(domain-tag + params)`, domain-separated), impostor-proofing (write-once `keyGov` → single FtbGov). Immutable (no `management` import). All FTB-out paths (`Slash`, `Delist`) vote-gated; CEI-correct.

**Notes (not blockers):** same inert-owner posture as treasury (residual `keyOwner`, only power is write-once `Configure`, no `Update`, no renounce). Minor: the `Slash` comment says the sink "may be neither the committee nor the project," but the code enforces only `!= project` (the "not committee" clause is moot post-de-keying).

---

## Status after the code-level review (Sections A, B, C)

**Section A (pass-3 regression) — COMPLETE, all CLOSED:** dividends D-1/D-2, treasury T1/T2, bondvault BV-01/BV-02. Every pass-3 CRITICAL/HIGH on the renounce set is remediated in the code being frozen.
**Section B (ftb_gov executor) — SOUND:** vote math integer-exact, one-way renounce; its two deferred checks (replay, subject/impostor) are verified satisfied in both executors.
**Section C (de-keying) — VERIFIED:** treasury + bondvault route all spending through `passed(govID)` via `requireGov` (replay + subject + impostor correct); both immutable (no `management`); both carry an inert residual owner.

**Decisions for the owner (immutable after renounce):**
1. ftb_gov governance model — quorum = 1/6 of stake *snapshotted at propose* + current-stake vote weight (plutocratic; low-stake-at-propose = low bar); and vote-then-exit (capital committed ~1 day, not window-long). Confirm intended.
2. Inert-owner posture on treasury + bondvault — add an explicit `RenounceOwnership` (zero `keyOwner`) for a clean keyless audit, or document that a powerless post-Configure owner is acceptable.
3. Two stale/overstated comments to correct (treasury `SetAuditor` "committee only"; bondvault `Slash` sink "not committee").

**Remaining IAR work:** Section D (cs-canon's 5 `ContractManagement.Update` AMM freeze sites; expand `nef_determinism.sh` to cover `ftb_gov` + the release set) · Section E (operational renounce-sequence pre-checks) · exit criterion (confirm a *named* regression test per closed finding in the `*_test.go` files).

## Exit-criterion check — a named regression test per closed finding (verified 2026-12-15)

| Finding | Named test(s) | Status |
|---|---|---|
| dividends D-1 (upgrade key) | `TestUpgradeTimelock` (early `applyUpgrade` faults), `TestRenounceFreezesOwner` (post-renounce configure/upgrade fault, 2nd renounce faults) | COVERED |
| dividends D-2 (JIT) | `TestMinStakeLock` (same-block/flash unstake blocked), `TestUnstakeStopsAccrual`/`Validation` | COVERED (sweep-cooldown leg lives in lend tests) |
| ftb_gov quorum | `TestFailsQuorum` (`cast*6 < base`) | COVERED |
| ftb_gov supermajority | `TestFailsSupermajority` | COVERED |
| ftb_gov one-vote / window / weight | `TestOneVotePerAddress`, `TestWindowClosedAndValidation`, `TestNoStakeNoVote` | COVERED |
| ftb_gov configure + renounce | `TestConfigureAndRenounce` | COVERED |
| treasury T1 (self-deal) | `TestParamValidationBeforeVote` (dev==aud), `TestAuditorMustBeVetted`, `TestGovLifecycle` (soak gate) | COVERED |
| treasury T2 (attest hash bind) | happy-path attest only — no test attests a WRONG 32-byte hash expecting "does not match the escrow's bound hash" | **GAP** |
| treasury replay / subject | `TestConsumedGuard` ("already executed"), `TestCreateSubjectMustMatch` | COVERED |
| bondvault BV-01 (refund hijack) | `TestBondRequiresRegistration`, `TestBondSplitsAndTopsUp` (refund = registered project), `TestRegisterGating` | COVERED |
| bondvault BV-02 (slash sink) | `TestSlashThenDelist` (slash→registered sink), `TestRegisterGating` (sink redirect blocked) | COVERED |
| bondvault replay (consumed guard) | no-pass + subject-mismatch tested, but no test executes the SAME passed govID twice expecting "already executed" | **GAP** |

**Two tests to add (coverage completeness; the code paths are already correct):**
1. treasury: `attest(id, wrongHash)` on an open escrow → `InvokeFail("does not match the escrow's bound hash")` — the T2 adversarial path.
2. bondvault: execute a passed govID twice (register or slash) → `InvokeFail("already executed")` — the consumed guard, parity with treasury's `TestConsumedGuard` (bondvault shares the identical `requireGov` pattern, so the mechanism is already proven in treasury; this is bondvault's own coverage).

## Gate-2 status — code review COMPLETE, conformance green (2026-12-15)

The in-house adversarial review of the renounce set (FtbGov + treasury + bondvault + dividends) is complete at the code level: every pass-3 CRITICAL/HIGH is closed AND now backed by a named regression test, FtbGov is reviewed and its NEF proven reproducible (added to `nef_determinism.sh` alongside `ftb_commandments` + `ftb_loanbook`). `make conformance` is green end to end with the two added tests and the expanded determinism loop.

**Remaining for gate-2 sign-off:** the three owner decisions above (governance model, inert-owner posture, two stale comments).

**Scope note:** the five cs-canon `ContractManagement.Update` sites are in the vendored **Flamingo AMM** (C#) — a separate Class-A upgrade-key item that cs-canon tracks non-failingly, NOT part of the FtbGov/dividends renounce set (the gate-2 IAR scope) or its NEF freeze (gate 4). The AMM's own freeze is a separate track toward the full keyless posture.

## Owner's decisions — resolved by the razor (2026-12-16)

Delegated to Occam's razor (parsimony + the milestone's keyless telos):

1. **Governance model — KEEP as specced.** 1/6-of-staked-at-propose quorum + current-stake weight is the leanest coherent design, already built/tested/reproducible; a total-supply or time-averaged basis adds the assumption that idle holders belong in the quorum denominator, without a necessity. The low-stake-window property is the accepted cost of the simplest electorate. No change.
2. **Inert owner — REMOVED.** A `keyOwner` that can do nothing is an entity without necessity and contradicts the milestone's "no owner key" statement. `RenounceOwnership` (via `storage.Delete(keyOwner)`; `requireOwner` already faults "owner not set" on a nil owner) added to treasury + bondvault → the whole gov/earn stack is now uniformly, provably keyless. The renounce sequence (E) gains two steps: `treasury.renounceOwnership` + `bondvault.renounceOwnership` after their bind-verify.
3. **Comments — FIXED** (treasury `SetAuditor`, bondvault `Slash` sink) to the vote-gated reality.

Tests: `TestRenounceFreezesOwner` added to both suites (non-owner faults, owner renounces, second renounce faults "owner not set", vote-gated spending survives). treasury + bondvault (and their `_r2` twins, same source) NEFs legitimately change → NEF_RELEASE to be re-recorded pre-freeze.
