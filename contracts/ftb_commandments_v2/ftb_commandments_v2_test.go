// Neotest suite for FtbCommandmentsV2: it stands up a real ballot, votes it to a pass,
// then proves the keyless ink (permissionless caller, numbering continues from startCount)
// and every reject path -- root mismatch, window still open, no 2/3 supermajority,
// double-ink, out-of-range entry.
package ftbcommandmentsv2_test

import (
	"math/big"
	"testing"

	"github.com/freethebird/ftb/pkg/merkle"
	"github.com/nspcc-dev/neo-go/pkg/neotest"
	"github.com/nspcc-dev/neo-go/pkg/neotest/chain"
	"github.com/nspcc-dev/neo-go/pkg/vm/stackitem"
)

func proofArg(p [][]byte) []any {
	a := make([]any, len(p))
	for i, s := range p {
		a[i] = s
	}
	return a
}

func TestInkFromPinnedBallot(t *testing.T) {
	bc, validator := chain.NewSingle(t)
	e := neotest.NewExecutor(t, bc, validator, validator)
	owner := e.NewAccount(t)
	voter := e.NewAccount(t)

	leaves := [][]byte{merkle.Leaf(voter.ScriptHash(), big.NewInt(1000))}
	root, proofs := merkle.Build(leaves)

	bC := neotest.CompileFile(t, e.Validator.ScriptHash(), "../ballot/ballot.go", "../ballot/ballot.yml")
	e.DeployContract(t, bC, owner.ScriptHash().BytesBE())
	end := int(bc.BlockHeight()) + 3
	e.NewInvoker(bC.Hash, owner).Invoke(t, stackitem.Null{}, "configure", root, 3, end)
	e.NewInvoker(bC.Hash, voter).Invoke(t, stackitem.Null{}, "vote", voter.ScriptHash(), 1000, 1, proofArg(proofs[0]))
	for i := 0; i < 5; i++ {
		e.AddNewBlock(t)
	}

	entry := []any{bC.Hash.BytesBE(), "Neo X native + N3<->NeoX HTLC link?", []any{"Approve", "Reject", "Abstain"}, "approved: Neo X native + the HTLC link"}
	data := []any{root, 3, []any{entry}}
	vC := neotest.CompileFile(t, e.Validator.ScriptHash(), "ftb_commandments_v2.go", "ftb_commandments_v2.yml")
	e.DeployContract(t, vC, data)

	v := e.NewInvoker(vC.Hash, owner)
	v.Invoke(t, stackitem.Make(3), "count")

	stranger := e.NewAccount(t) // permissionless: anyone can trigger the ink
	e.NewInvoker(vC.Hash, stranger).Invoke(t, stackitem.Null{}, "ink", 0)
	v.Invoke(t, stackitem.Make(4), "count")

	v.InvokeAndCheck(t, func(t testing.TB, stack []stackitem.Item) {
		arr := stack[0].Value().([]stackitem.Item)
		if len(arr) != 9 {
			t.Fatalf("want 9 fields, got %d", len(arr))
		}
		num, _ := arr[0].TryInteger()
		if num.Int64() != 4 {
			t.Fatalf("number=%d, want 4", num.Int64())
		}
		w, _ := arr[5].TryInteger()
		if w.Int64() != 1 {
			t.Fatalf("winner=%d, want 1 (Approve)", w.Int64())
		}
		tl := arr[4].Value().([]stackitem.Item)
		t0, _ := tl[0].TryInteger()
		if t0.Int64() != 1000 {
			t.Fatalf("tally[1]=%d, want 1000", t0.Int64())
		}
	}, "commandment", 4)

	v.InvokeFail(t, "already inked", "ink", 0)
	v.InvokeFail(t, "entry index out of range", "ink", 1)
}

func TestInkRejectsStillOpen(t *testing.T) {
	bc, validator := chain.NewSingle(t)
	e := neotest.NewExecutor(t, bc, validator, validator)
	owner := e.NewAccount(t)
	voter := e.NewAccount(t)
	leaves := [][]byte{merkle.Leaf(voter.ScriptHash(), big.NewInt(1000))}
	root, proofs := merkle.Build(leaves)
	bC := neotest.CompileFile(t, e.Validator.ScriptHash(), "../ballot/ballot.go", "../ballot/ballot.yml")
	e.DeployContract(t, bC, owner.ScriptHash().BytesBE())
	end := int(bc.BlockHeight()) + 1000 // far future: stays open
	e.NewInvoker(bC.Hash, owner).Invoke(t, stackitem.Null{}, "configure", root, 3, end)
	e.NewInvoker(bC.Hash, voter).Invoke(t, stackitem.Null{}, "vote", voter.ScriptHash(), 1000, 1, proofArg(proofs[0]))
	entry := []any{bC.Hash.BytesBE(), "Q?", []any{"Approve", "Reject", "Abstain"}, "r"}
	vC := neotest.CompileFile(t, e.Validator.ScriptHash(), "ftb_commandments_v2.go", "ftb_commandments_v2.yml")
	e.DeployContract(t, vC, []any{root, 3, []any{entry}})
	e.NewInvoker(vC.Hash, owner).InvokeFail(t, "voting window still open", "ink", 0)
}

func TestInkRejectsNotPassed(t *testing.T) {
	bc, validator := chain.NewSingle(t)
	e := neotest.NewExecutor(t, bc, validator, validator)
	owner := e.NewAccount(t)
	v1 := e.NewAccount(t)
	v2 := e.NewAccount(t)
	leaves := [][]byte{
		merkle.Leaf(v1.ScriptHash(), big.NewInt(1000)),
		merkle.Leaf(v2.ScriptHash(), big.NewInt(1000)),
	}
	root, proofs := merkle.Build(leaves)
	bC := neotest.CompileFile(t, e.Validator.ScriptHash(), "../ballot/ballot.go", "../ballot/ballot.yml")
	e.DeployContract(t, bC, owner.ScriptHash().BytesBE())
	end := int(bc.BlockHeight()) + 3
	e.NewInvoker(bC.Hash, owner).Invoke(t, stackitem.Null{}, "configure", root, 3, end)
	e.NewInvoker(bC.Hash, v1).Invoke(t, stackitem.Null{}, "vote", v1.ScriptHash(), 1000, 1, proofArg(proofs[0]))
	e.NewInvoker(bC.Hash, v2).Invoke(t, stackitem.Null{}, "vote", v2.ScriptHash(), 1000, 2, proofArg(proofs[1]))
	for i := 0; i < 5; i++ {
		e.AddNewBlock(t)
	}
	entry := []any{bC.Hash.BytesBE(), "Q?", []any{"Approve", "Reject", "Abstain"}, "r"}
	vC := neotest.CompileFile(t, e.Validator.ScriptHash(), "ftb_commandments_v2.go", "ftb_commandments_v2.yml")
	e.DeployContract(t, vC, []any{root, 3, []any{entry}})
	e.NewInvoker(vC.Hash, owner).InvokeFail(t, "no 2/3 supermajority", "ink", 0)
}

func TestInkRejectsRootMismatch(t *testing.T) {
	bc, validator := chain.NewSingle(t)
	e := neotest.NewExecutor(t, bc, validator, validator)
	owner := e.NewAccount(t)
	voter := e.NewAccount(t)
	leaves := [][]byte{merkle.Leaf(voter.ScriptHash(), big.NewInt(1000))}
	root, proofs := merkle.Build(leaves)
	bC := neotest.CompileFile(t, e.Validator.ScriptHash(), "../ballot/ballot.go", "../ballot/ballot.yml")
	e.DeployContract(t, bC, owner.ScriptHash().BytesBE())
	end := int(bc.BlockHeight()) + 3
	e.NewInvoker(bC.Hash, owner).Invoke(t, stackitem.Null{}, "configure", root, 3, end)
	e.NewInvoker(bC.Hash, voter).Invoke(t, stackitem.Null{}, "vote", voter.ScriptHash(), 1000, 1, proofArg(proofs[0]))
	for i := 0; i < 5; i++ {
		e.AddNewBlock(t)
	}
	wrongRoot := make([]byte, 32)
	for i := range wrongRoot {
		wrongRoot[i] = 0xff
	}
	entry := []any{bC.Hash.BytesBE(), "Q?", []any{"Approve", "Reject", "Abstain"}, "r"}
	vC := neotest.CompileFile(t, e.Validator.ScriptHash(), "ftb_commandments_v2.go", "ftb_commandments_v2.yml")
	e.DeployContract(t, vC, []any{wrongRoot, 3, []any{entry}})
	e.NewInvoker(vC.Hash, owner).InvokeFail(t, "ballot electorate root mismatch", "ink", 0)
}
