// inkcommandments2 deploys FtbCommandmentsV2 -- the keyless "living ledger" -- pinned to the
// four passed expansion ballots, then inks commandments 4-7 and reads back Count() == 7.
//
// It reads each ballot's root/endBlock/tally LIVE and refuses to proceed unless all four are
// closed, share one electorate root, and carry a 2/3 Approve supermajority, so a bad input is
// caught BEFORE the immutable deploy. The electorate root is taken from the ballots
// themselves (no byte-order guesswork). There is no owner and nothing is renounced: the
// contract is keyless from birth. It deploys ONLY this one contract.
//
//	# read-only dry run against MainNet (no wallet needed):
//	go run ./cmd/inkcommandments2 -config cmd/inkcommandments2/config.mainnet.json -preflight
//	# the real deploy + inks (needs the wallet + FTB_DEPLOY_PASS):
//	go run ./cmd/inkcommandments2 -config cmd/inkcommandments2/config.mainnet.json
//
// Pre-req: compile v2 into contracts_dir (kept out of build/ so `make conformance` stays clean):
//
//	mkdir -p /tmp/ftbv2 && neo-go contract compile \
//	  -i contracts/ftb_commandments_v2/ftb_commandments_v2.go \
//	  -c contracts/ftb_commandments_v2/ftb_commandments_v2.yml \
//	  -o /tmp/ftbv2/ftb_commandments_v2.nef -m /tmp/ftbv2/ftb_commandments_v2.manifest.json
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nspcc-dev/neo-go/pkg/core/state"
	"github.com/nspcc-dev/neo-go/pkg/encoding/address"
	"github.com/nspcc-dev/neo-go/pkg/rpcclient"
	"github.com/nspcc-dev/neo-go/pkg/rpcclient/actor"
	"github.com/nspcc-dev/neo-go/pkg/rpcclient/invoker"
	"github.com/nspcc-dev/neo-go/pkg/rpcclient/management"
	"github.com/nspcc-dev/neo-go/pkg/smartcontract/manifest"
	"github.com/nspcc-dev/neo-go/pkg/smartcontract/nef"
	"github.com/nspcc-dev/neo-go/pkg/util"
	"github.com/nspcc-dev/neo-go/pkg/wallet"
)

type config struct {
	RPC          string `json:"rpc"`
	Wallet       string `json:"wallet"`
	Password     string `json:"password"`
	PasswordEnv  string `json:"password_env"`
	ContractsDir string `json:"contracts_dir"`
}

// entry is one pinned, inkable ballot: the on-chain source plus the curated human text that
// genesis also carried as data. The tally and winner are read LIVE from the ballot, not here.
type entry struct {
	ballot   string // source ballot, 0x StringLE (as displayed on-chain)
	question string
	options  []any
	ratified string
}

// startCount continues the canon: the sealed genesis charter holds commandments 1-3, so the
// first ink here is commandment 4.
const startCount = 3

// The four passed MainNet expansion mandates (docs/governance/ftb-expansion-ballots-mainnet-deployed.md),
// with the wording ratified for the record. FIXED and immutable once deployed.
var commandments = []entry{
	{
		ballot:   "0x5f1c2d33a12e22e60fe4973fbd864c39f1c7f1fc",
		question: "Neo X native deployment, and the Neo N3 <-> Neo X HTLC link?",
		options:  []any{"Approve", "Reject", "Abstain"},
		ratified: "approved: build FTB native on Neo X as a clean-room Solidity core (AMM, loan book, governance, migrator), renounced and community-seeded as on Neo N3, linked to the N3 home only by non-custodial HTLC atomic swaps -- no bridge, no lock-mint, no wrapped FTB.",
	},
	{
		ballot:   "0x0fc842913762ae7f3eeffe04962de843358fef0d",
		question: "Ownerless prediction markets, resolved by FTB governance?",
		options:  []any{"Approve", "Reject", "Abstain"},
		ratified: "approved: build ownerless prediction markets resolved by the FTB governance vote -- no external oracle, no admin resolver -- on complete-set collateral, with a void-and-refund fallback when governance cannot resolve.",
	},
	{
		ballot:   "0xa05e901f43c03d6dd2a91f96a13bade9777432e3",
		question: "Ownerless perpetuals and options?",
		options:  []any{"Approve", "Reject", "Abstain"},
		ratified: "approved: build ownerless perps and options priced by a reporter-keyless oracle, with isolated per-position risk and hard caps -- never a shared counterparty vault.",
	},
	{
		ballot:   "0x1729499377d61a619e01a11615b130ee39a8621c",
		question: "Non-custodial cross-chain access to Bitcoin, Monero, and Zcash by HTLC?",
		options:  []any{"Approve", "Reject", "Abstain"},
		ratified: "approved: build non-custodial HTLC atomic-swap access to Bitcoin and Zcash (and Monero by adaptor signatures when proven) -- FTB holds no foreign asset, no bridge, no TSS or multisig vault.",
	},
}

func main() {
	cfgPath := flag.String("config", "config.json", "inkcommandments2 config JSON")
	preflight := flag.Bool("preflight", false, "read-only: verify the four ballots and print the preview; deploy nothing")
	flag.Parse()

	var cfg config
	raw, err := os.ReadFile(*cfgPath) // #nosec G304 -- operator tool: path is the operator's own CLI arg
	check(err)
	check(json.Unmarshal(raw, &cfg))

	cli, err := rpcclient.New(context.Background(), cfg.RPC, rpcclient.Options{RequestTimeout: 60 * time.Second})
	check(err)
	check(cli.Init())

	inv := invoker.New(cli, nil)
	cnt, err := cli.GetBlockCount()
	check(err)
	height := int(cnt) - 1
	fmt.Printf("RPC %s  chain height %d\n", cfg.RPC, height)

	// ---- pre-flight: read the four ballots live; verify closed + 2/3 Approve + one electorate ----
	var root []byte
	for idx, c := range commandments {
		h := mustHash(c.ballot)
		rb := readBytes(inv, h, "root")
		if idx == 0 {
			root = rb
		} else if !bytesEq(rb, root) {
			check(fmt.Errorf("ballot %d root differs from ballot 1 -- not one electorate", idx+1))
		}
		end := readInt(inv, h, "endBlock")
		nopt := readInt(inv, h, "numOptions")
		cast, win, winT := 0, 0, -1
		tallies := make([]int, 0, nopt)
		for o := 1; o <= nopt; o++ {
			tv := readInt(inv, h, "tally", o)
			tallies = append(tallies, tv)
			cast += tv
			if tv > winT {
				winT = tv
				win = o
			}
		}
		num := startCount + 1 + idx
		fmt.Printf("\ncommandment %d  <-  ballot %s\n", num, c.ballot)
		fmt.Printf("  question : %s\n", c.question)
		fmt.Printf("  endBlock : %d  (closed=%v)\n", end, height > end)
		fmt.Printf("  tallies  : %v  cast=%d  winner=option %d\n", tallies, cast, win)
		if height <= end {
			check(fmt.Errorf("ballot %d window still open (endBlock %d >= height %d)", num, end, height))
		}
		if cast == 0 || winT*3 < cast*2 {
			check(fmt.Errorf("ballot %d has no 2/3 supermajority (winner option %d = %d of %d cast)", num, win, winT, cast))
		}
		if win != 1 {
			fmt.Printf("  NOTE: winning option is %d, not 1 (Approve) -- the ratified text assumes Approve\n", win)
		}
	}
	fmt.Printf("\nelectorate root (read from the ballots): 0x%x\n", root)

	if *preflight {
		fmt.Println("\n-preflight OK: all four ballots are closed and carry a 2/3 supermajority. Nothing deployed.")
		return
	}

	// ---- deploy v2 + ink 4..7 (needs the wallet) ----
	w, err := wallet.NewWalletFromFile(cfg.Wallet)
	check(err)
	acc := w.Accounts[0]
	check(acc.Decrypt(resolvePassword(cfg), w.Scrypt))
	sender := acc.ScriptHash()
	act, err := actor.NewSimple(cli, acc)
	check(err)
	mgmt := management.New(act)
	fmt.Printf("\ndeployer: %s (0x%s)\n", address.Uint160ToString(sender), sender.StringLE())

	var ents []any
	for _, c := range commandments {
		ents = append(ents, []any{mustHash(c.ballot).BytesBE(), c.question, c.options, c.ratified})
	}
	data := []any{root, startCount, ents}

	ne, m := load(cfg.ContractsDir, "ftb_commandments_v2")
	cmdHash := state.CreateContractHash(sender, ne.Checksum, m.Name)
	if _, e := cli.GetContractStateByAddressOrName("0x" + cmdHash.StringLE()); e == nil {
		fmt.Printf("reusing ftb_commandments_v2 -> 0x%s (already on-chain)\n", cmdHash.StringLE())
	} else {
		txh, vub, derr := mgmt.Deploy(&ne, m, data)
		check(derr)
		_, derr = act.WaitSuccess(context.Background(), txh, vub, derr)
		check(derr)
		fmt.Printf("deployed ftb_commandments_v2 -> 0x%s  tx 0x%s\n", cmdHash.StringLE(), txh.StringLE())
	}

	for i := range commandments {
		txh, vub, cerr := act.SendCall(cmdHash, "ink", i)
		check(cerr)
		_, cerr = act.WaitSuccess(context.Background(), txh, vub, cerr)
		check(cerr)
		fmt.Printf("  ink %d (commandment %d)  tx 0x%s\n", i, startCount+1+i, txh.StringLE())
	}

	got := readInt(inv, cmdHash, "count")
	want := startCount + len(commandments)
	fmt.Printf("\nFtbCommandmentsV2 Count() = %d (want %d)\n", got, want)
	if got != want {
		check(fmt.Errorf("count mismatch: got %d, want %d", got, want))
	}
	fmt.Printf("FTB_COMMANDMENTS_V2 0x%s\n", cmdHash.StringLE())
	fmt.Println("\nCommandments 4-7 inked, keyless. No owner, nothing to renounce.")
	fmt.Println("Next: point web/js/mod-commandments.js at both instruments (genesis 1-3, v2 4-7).")
}

// ---- helpers ----

func readBytes(inv *invoker.Invoker, h util.Uint160, method string, args ...any) []byte {
	res, err := inv.Call(h, method, args...)
	check(err)
	if res.State != "HALT" {
		check(fmt.Errorf("%s on 0x%s faulted: %s", method, h.StringLE(), res.FaultException))
	}
	b, err := res.Stack[0].TryBytes()
	check(err)
	return b
}

func readInt(inv *invoker.Invoker, h util.Uint160, method string, args ...any) int {
	res, err := inv.Call(h, method, args...)
	check(err)
	if res.State != "HALT" {
		check(fmt.Errorf("%s on 0x%s faulted: %s", method, h.StringLE(), res.FaultException))
	}
	bi, err := res.Stack[0].TryInteger()
	check(err)
	return int(bi.Int64())
}

func load(dir, name string) (nef.File, *manifest.Manifest) {
	nb, err := os.ReadFile(filepath.Join(dir, name+".nef")) // #nosec G304 -- operator tool
	check(err)
	ne, err := nef.FileFromBytes(nb)
	check(err)
	mb, err := os.ReadFile(filepath.Join(dir, name+".manifest.json")) // #nosec G304 -- operator tool
	check(err)
	m := &manifest.Manifest{}
	check(json.Unmarshal(mb, m))
	return ne, m
}

func strip0x(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		return s[2:]
	}
	return s
}

func mustHash(s string) util.Uint160 {
	h, err := util.Uint160DecodeStringLE(strip0x(s))
	check(err)
	return h
}

func bytesEq(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func resolvePassword(cfg config) string {
	if cfg.PasswordEnv != "" {
		p := os.Getenv(cfg.PasswordEnv)
		if p == "" {
			check(fmt.Errorf("password_env %q set but empty in environment", cfg.PasswordEnv))
		}
		return p
	}
	return cfg.Password
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
