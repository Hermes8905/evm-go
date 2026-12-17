package uma

import (
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestResolveSearchConfig(t *testing.T) {
	r, l, err := resolveSearchConfig(0, 0)
	if err != nil {
		t.Fatalf("resolveSearchConfig(0, 0): %v", err)
	}
	if r != DefaultProposalBlockRadius || l != DefaultProposalLookbackBlocks {
		t.Errorf("defaults = (%d, %d), want (%d, %d)", r, l, DefaultProposalBlockRadius, DefaultProposalLookbackBlocks)
	}

	r, l, err = resolveSearchConfig(1200, 8000)
	if err != nil {
		t.Fatalf("resolveSearchConfig(1200, 8000): %v", err)
	}
	if r != 1200 || l != 8000 {
		t.Errorf("custom = (%d, %d), want (1200, 8000)", r, l)
	}

	if _, _, err := resolveSearchConfig(-1, 0); err == nil {
		t.Fatal("negative block radius should fail")
	}
	if _, _, err := resolveSearchConfig(0, -10); err == nil {
		t.Fatal("negative lookback blocks should fail")
	}
}

func TestNewProposerValidation(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}

	if _, err := NewProposer(ProposerConfig{
		RPCURL:      "http://127.0.0.1:8545",
		PrivateKey:  key,
		BlockRadius: -5,
	}); err == nil {
		t.Fatal("negative BlockRadius should fail before dialing")
	}

	if _, err := NewProposer(ProposerConfig{
		RPCURL:         "http://127.0.0.1:8545",
		PrivateKey:     key,
		LookbackBlocks: -1,
	}); err == nil {
		t.Fatal("negative LookbackBlocks should fail before dialing")
	}

	if _, err := NewProposer(ProposerConfig{PrivateKey: key}); err == nil {
		t.Fatal("empty RPCURL should fail")
	}
}

func TestBlockWindows(t *testing.T) {
	from, to := blockWindowAround(10000, 5000, 50000)
	if from != 5000 || to != 15000 {
		t.Errorf("normal window = [%d,%d], want [5000,15000]", from, to)
	}

	from, to = blockWindowAround(2000, 5000, 50000)
	if from != 0 || to != 7000 {
		t.Errorf("low-clamped window = [%d,%d], want [0,7000]", from, to)
	}

	from, to = blockWindowAround(48000, 5000, 50000)
	if from != 43000 || to != 50000 {
		t.Errorf("high-clamped window = [%d,%d], want [43000,50000]", from, to)
	}

	from, to = fallbackLookbackWindow(50000, 20000)
	if from != 30000 || to != 50000 {
		t.Errorf("fallback normal = [%d,%d], want [30000,50000]", from, to)
	}

	from, to = fallbackLookbackWindow(1000, 20000)
	if from != 0 || to != 1000 {
		t.Errorf("fallback clamped = [%d,%d], want [0,1000]", from, to)
	}
}

func TestMatchPriceRequestLog(t *testing.T) {
	parsed, err := abi.JSON(strings.NewReader(RequestPriceEventABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}
	ev := parsed.Events["RequestPrice"]

	requester := common.HexToAddress("0x4444444444444444444444444444444444444444")
	currency := common.HexToAddress("0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174")
	var id [32]byte
	copy(id[:], []byte("YES_OR_NO_QUERY"))

	makeLog := func(block uint64, ts int64, ancillary string) types.Log {
		data, packErr := ev.Inputs.NonIndexed().Pack(id, big.NewInt(ts), []byte(ancillary), currency, big.NewInt(0), big.NewInt(0))
		if packErr != nil {
			t.Fatalf("pack log: %v", packErr)
		}
		return types.Log{
			Topics:      []common.Hash{ev.ID, common.BytesToHash(common.LeftPadBytes(requester.Bytes(), 32))},
			Data:        data,
			BlockNumber: block,
		}
	}

	logs := []types.Log{
		makeLog(100, 1000, "q: title: Older market?, market_id: 123"),
		{Topics: []common.Hash{ev.ID}, Data: []byte{0xff}}, // malformed log skipped
		makeLog(200, 2000, "q: title: Newer market?, market_id: 123"),
		makeLog(300, 3000, "q: title: Distinct Question?, market_id: 456"),
	}

	// Matches newest log by market_id.
	got := matchPriceRequestLog(ev, logs, ProposalMarket{ID: "123", Question: "Older market?"})
	if got == nil || got.BlockNumber != 200 {
		t.Fatalf("market_id match = %+v, want block 200", got)
	}

	// Matches by Question when ID is absent.
	got = matchPriceRequestLog(ev, logs, ProposalMarket{Question: "Distinct Question?"})
	if got == nil || got.BlockNumber != 300 {
		t.Fatalf("question match = %+v, want block 300", got)
	}

	// Unmatched returns nil.
	if got := matchPriceRequestLog(ev, logs, ProposalMarket{ID: "999", Question: "No such market"}); got != nil {
		t.Fatalf("unmatched = %+v, want nil", got)
	}
}

func TestProposerMissingResolvedByAndClose(t *testing.T) {
	p := &Proposer{}
	p.Close()

	if p.effectiveBlockRadius() != DefaultProposalBlockRadius {
		t.Errorf("default block radius = %d, want %d", p.effectiveBlockRadius(), DefaultProposalBlockRadius)
	}
	if p.effectiveLookbackBlocks() != DefaultProposalLookbackBlocks {
		t.Errorf("default lookback = %d, want %d", p.effectiveLookbackBlocks(), DefaultProposalLookbackBlocks)
	}

	_, err := p.ProposeMarketOutcome(ProposalMarket{ConditionID: "0xabc", ResolvedBy: "  "}, "Yes")
	if err == nil || !strings.Contains(err.Error(), "does not expose resolvedBy") {
		t.Fatalf("err = %v, want missing resolvedBy error", err)
	}
}
