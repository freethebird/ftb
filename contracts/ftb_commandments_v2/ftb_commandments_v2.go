// Package ftbcommandmentsv2 is the keyless continuation of FtbCommandments -- the "living
// ledger" that carries the stone commandments past the sealed genesis three.
//
// Genesis (FtbCommandments) is a one-shot, owner-inked-then-renounced charter: the three
// MainNet launch-term votes, frozen forever. This successor records the decided votes that
// came after, keyless from birth. The authorised ballots are PINNED at deploy -- the exact
// ballot hashes, the canonical electorate root, and the curated human text, all immutable --
// and Ink writes a commandment only after re-deriving its outcome LIVE from the pinned
// ballot: the window must be closed and one option must hold a 2/3 supermajority of the
// weight cast. There is no owner. The authority is the pinned curation plus the on-chain
// tally, so anyone may trigger an ink and no one can forge one. startCount seeds the
// numbering so the record continues the genesis canon (on MainNet startCount = 3, so the
// first ink is commandment 4).
//
// The record shape is identical to genesis so the front end reads both as one wall:
//
//	[number, question, sourceBallot, options, tallies, winner, ratified, inkedHeight, inkedTime]
//
// It holds no funds and mints nothing; it only reads the pinned ballots (root/endBlock/
// numOptions/tally) and writes its own record. Reference implementation. Internal audit
// lineage only. Verify before trusting value.
package ftbcommandmentsv2

import (
	"github.com/nspcc-dev/neo-go/pkg/interop"
	"github.com/nspcc-dev/neo-go/pkg/interop/contract"
	"github.com/nspcc-dev/neo-go/pkg/interop/native/ledger"
	"github.com/nspcc-dev/neo-go/pkg/interop/native/std"
	"github.com/nspcc-dev/neo-go/pkg/interop/runtime"
	"github.com/nspcc-dev/neo-go/pkg/interop/storage"
)

var (
	keyRoot    = []byte{0x01} // canonical electorate (snapshot) root, pinned at deploy
	keyCount   = []byte{0x02} // commandments inked so far (seeded to startCount)
	keyEntries = []byte{0x03} // number of pinned entries
	prefixCmd  = []byte{0x10} // prefixCmd + byte(number) -> std.Serialize(record)  (genesis shape)
	prefixHash = []byte{0x11} // prefixHash + byte(i) -> pinned ballot hash for entry i
	prefixText = []byte{0x12} // prefixText + byte(i) -> std.Serialize([question, options, ratified])
	prefixDone = []byte{0x13} // prefixDone + byte(i) -> 1 once entry i is inked (consumed-guard)
)

//lint:ignore U1000 VM entry point, invoked by the chain via the manifest, not from Go
func _deploy(data any, isUpdate bool) {
	if isUpdate {
		return
	}
	ctx := storage.GetContext()
	arr := data.([]any)
	if len(arr) != 3 {
		panic("deploy: data = [electorateRoot, startCount, entries]")
	}
	root := arr[0].([]byte)
	if len(root) != 32 {
		panic("deploy: electorate root must be 32 bytes")
	}
	start := arr[1].(int)
	if start < 0 || start > 254 {
		panic("deploy: startCount out of range")
	}
	entries := arr[2].([]any)
	n := len(entries)
	if n < 1 || n > 32 {
		panic("deploy: need 1..32 pinned entries")
	}
	storage.Put(ctx, keyRoot, root)
	storage.Put(ctx, keyCount, start)
	storage.Put(ctx, keyEntries, n)
	for i := 0; i < n; i++ {
		e := entries[i].([]any)
		if len(e) != 4 {
			panic("deploy: entry = [ballotHash, question, options, ratified]")
		}
		bh := e[0].([]byte)
		if len(bh) != 20 {
			panic("deploy: ballot hash must be 20 bytes")
		}
		question := e[1].(string)
		if len(question) == 0 {
			panic("deploy: question required")
		}
		options := e[2].([]any)
		if len(options) < 2 {
			panic("deploy: need >= 2 options")
		}
		ratified := e[3].(string)
		if len(ratified) == 0 {
			panic("deploy: ratified required")
		}
		ib := byte(i) // #nosec G115 -- i bounded 0..31 above
		storage.Put(ctx, append(prefixHash, ib), bh)
		storage.Put(ctx, append(prefixText, ib), std.Serialize([]any{question, options, ratified}))
	}
}

// Ink writes the next commandment (count+1) by re-deriving entry i's outcome live from its
// pinned ballot. Permissionless: no owner, no admin. It rejects a wrong electorate root, a
// window that is still open, a ballot with no 2/3 supermajority, and a second ink of the
// same entry.
func Ink(i int) {
	ctx := storage.GetContext()
	entries := getInt(keyEntries)
	if i < 0 || i >= entries {
		panic("ink: entry index out of range")
	}
	ib := byte(i) // #nosec G115 -- bounded 0..entries-1 (<=31) above
	if storage.Get(ctx, append(prefixDone, ib)) != nil {
		panic("ink: entry already inked")
	}
	ballot := storage.Get(ctx, append(prefixHash, ib)).(interop.Hash160)

	// legitimacy: the pinned ballot must carry the canonical electorate root
	root := storage.Get(ctx, keyRoot).([]byte)
	bRoot := contract.Call(ballot, "root", contract.ReadOnly).([]byte)
	if !bytesEqual(root, bRoot) {
		panic("ink: ballot electorate root mismatch")
	}

	// passed: the window must be closed, and one option must hold a 2/3 supermajority of all
	// weight cast. Re-derived live from the ballot, never a flag. (Abstain counts as cast,
	// per "2/3 of weight cast"; confirmed against the declared rule in IAR.)
	end := contract.Call(ballot, "endBlock", contract.ReadOnly).(int)
	if ledger.CurrentIndex() <= end {
		panic("ink: voting window still open")
	}
	numOpts := contract.Call(ballot, "numOptions", contract.ReadOnly).(int)
	tallies := []int{}
	cast := 0
	winner := 0
	winTally := -1
	for o := 1; o <= numOpts; o++ {
		to := contract.Call(ballot, "tally", contract.ReadOnly, o).(int)
		tallies = append(tallies, to)
		cast += to
		if to > winTally {
			winTally = to
			winner = o
		}
	}
	if cast == 0 {
		panic("ink: no votes cast")
	}
	if winTally*3 < cast*2 {
		panic("ink: no 2/3 supermajority")
	}

	number := getInt(keyCount) + 1
	if number < 1 || number > 255 {
		panic("ink: number out of range")
	}
	txt := std.Deserialize(storage.Get(ctx, append(prefixText, ib)).([]byte)).([]any)
	question := txt[0].(string)
	options := txt[1].([]any)
	ratified := txt[2].(string)

	rec := []any{number, question, ballot, options, tallies, winner, ratified, ledger.CurrentIndex(), runtime.GetTime()}
	storage.Put(ctx, append(prefixCmd, byte(number)), std.Serialize(rec)) // #nosec G115 -- number bounded 1..255 above
	storage.Put(ctx, keyCount, number)
	storage.Put(ctx, append(prefixDone, ib), []byte{1})
	runtime.Notify("Inked", number, winner, ratified)
}

// Commandment returns the inked record for a number:
// [number, question, sourceBallot, options, tallies, winner, ratified, inkedHeight, inkedTime].
func Commandment(number int) []any {
	if number < 1 || number > 255 {
		panic("no such commandment")
	}
	v := storage.Get(storage.GetContext(), append(prefixCmd, byte(number))) // #nosec G115 -- bounded 1..255 above
	if v == nil {
		panic("no such commandment")
	}
	return std.Deserialize(v.([]byte)).([]any)
}

// Count is the highest commandment number inked (seeded at deploy to continue the canon).
func Count() int { return getInt(keyCount) }

// Root exposes the pinned electorate root so anyone can check it against the published one.
func Root() []byte { return storage.Get(storage.GetContext(), keyRoot).([]byte) }

// EntryCount is the number of pinned, inkable ballots.
func EntryCount() int { return getInt(keyEntries) }

// PinnedBallot returns the ballot hash pinned at entry i.
func PinnedBallot(i int) interop.Hash160 {
	if i < 0 || i >= getInt(keyEntries) {
		panic("no such entry")
	}
	return storage.Get(storage.GetContext(), append(prefixHash, byte(i))).(interop.Hash160) // #nosec G115 -- bounded above
}

func getInt(key []byte) int {
	v := storage.Get(storage.GetContext(), key)
	if v == nil {
		return 0
	}
	return v.(int)
}

func bytesEqual(a []byte, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
