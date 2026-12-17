package uma

import (
	"bytes"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestNormalizeOutcome(t *testing.T) {
	oneEther := "1000000000000000000"
	halfEther := "500000000000000000"

	valid := []struct {
		raw       string
		wantPrice string
		wantLabel string
	}{
		{"yes", oneEther, "Yes"},
		{"YES", oneEther, "Yes"},
		{"  y  ", oneEther, "Yes"},
		{"1", oneEther, "Yes"},
		{"true", oneEther, "Yes"},
		{"no", "0", "No"},
		{"N", "0", "No"},
		{"0", "0", "No"},
		{"false", "0", "No"},
		{"cancel", halfEther, "Unknown"},
		{"unknown", halfEther, "Unknown"},
		{"split", halfEther, "Unknown"},
		{"50/50", halfEther, "Unknown"},
		{"5050", halfEther, "Unknown"},
		{"0.5", halfEther, "Unknown"},
	}

	for _, tc := range valid {
		price, label, err := NormalizeOutcome(tc.raw)
		if err != nil {
			t.Errorf("NormalizeOutcome(%q) unexpected error: %v", tc.raw, err)
			continue
		}
		if price.String() != tc.wantPrice || label != tc.wantLabel {
			t.Errorf("NormalizeOutcome(%q) = (%s, %q), want (%s, %q)", tc.raw, price.String(), label, tc.wantPrice, tc.wantLabel)
		}
	}

	for _, bad := range []string{"", "   ", "maybe", "2", "0.25"} {
		if _, _, err := NormalizeOutcome(bad); err == nil {
			t.Errorf("NormalizeOutcome(%q) = nil error, want error", bad)
		}
	}
}

func TestGetRequiredBond(t *testing.T) {
	cases := []struct {
		name string
		req  OptimisticRequest
		want string
	}{
		{
			name: "all_nil",
			req:  OptimisticRequest{},
			want: "0",
		},
		{
			name: "final_fee_only",
			req:  OptimisticRequest{FinalFee: big.NewInt(500)},
			want: "500",
		},
		{
			name: "bond_only",
			req:  OptimisticRequest{RequestSettings: requestSettings{Bond: big.NewInt(750_000_000)}},
			want: "750000000",
		},
		{
			name: "bond_plus_final_fee",
			req: OptimisticRequest{
				FinalFee:        big.NewInt(250_000_000),
				RequestSettings: requestSettings{Bond: big.NewInt(500_000_000)},
			},
			want: "750000000",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := GetRequiredBond(tc.req).String(); got != tc.want {
				t.Errorf("GetRequiredBond = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestMaxUint256(t *testing.T) {
	got := maxUint256()
	wantBytes := bytes.Repeat([]byte{0xff}, 32)
	if !bytes.Equal(got.Bytes(), wantBytes) {
		t.Errorf("maxUint256() = %x, want %x", got.Bytes(), wantBytes)
	}
}

func TestBuildERC20ApproveCalldata(t *testing.T) {
	spender := common.HexToAddress("0x1111111111111111111111111111111111111111")
	amount := maxUint256()

	calldata, err := buildERC20ApproveCalldata(spender, amount)
	if err != nil {
		t.Fatalf("buildERC20ApproveCalldata: %v", err)
	}
	if got := hex.EncodeToString(calldata[:4]); got != "095ea7b3" {
		t.Fatalf("selector = %s, want 095ea7b3", got)
	}

	parsed, err := abi.JSON(strings.NewReader(ERC20AllowanceABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}
	vals, err := parsed.Methods["approve"].Inputs.Unpack(calldata[4:])
	if err != nil {
		t.Fatalf("unpack approve inputs: %v", err)
	}
	if vals[0].(common.Address) != spender {
		t.Errorf("spender = %s, want %s", vals[0].(common.Address).Hex(), spender.Hex())
	}
	if vals[1].(*big.Int).Cmp(amount) != 0 {
		t.Errorf("amount = %s, want %s", vals[1].(*big.Int).String(), amount.String())
	}
}

func TestBuildOracleProposePriceCalldata(t *testing.T) {
	requester := common.HexToAddress("0x2222222222222222222222222222222222222222")
	var identifier [32]byte
	copy(identifier[:], []byte("YES_OR_NO_QUERY"))
	timestamp := big.NewInt(1700000000)
	ancillary := []byte("q: title: Test market?, market_id: 42")
	price := new(big.Int).SetUint64(1_000_000_000_000_000_000)

	calldata, err := buildOracleProposePriceCalldata(requester, identifier, timestamp, ancillary, price)
	if err != nil {
		t.Fatalf("buildOracleProposePriceCalldata: %v", err)
	}

	parsed, err := abi.JSON(strings.NewReader(OptimisticOracleABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}
	method := parsed.Methods["proposePrice"]
	if !bytes.Equal(calldata[:4], method.ID) {
		t.Fatalf("selector = %x, want %x", calldata[:4], method.ID)
	}
	vals, err := method.Inputs.Unpack(calldata[4:])
	if err != nil {
		t.Fatalf("unpack proposePrice inputs: %v", err)
	}
	if vals[0].(common.Address) != requester {
		t.Errorf("requester mismatch")
	}
	if vals[1].([32]byte) != identifier {
		t.Errorf("identifier mismatch")
	}
	if vals[2].(*big.Int).Cmp(timestamp) != 0 {
		t.Errorf("timestamp mismatch")
	}
	if !bytes.Equal(vals[3].([]byte), ancillary) {
		t.Errorf("ancillaryData mismatch")
	}
	if vals[4].(*big.Int).Cmp(price) != 0 {
		t.Errorf("price mismatch")
	}
}

func TestDecodeRequestPriceLog(t *testing.T) {
	parsed, err := abi.JSON(strings.NewReader(RequestPriceEventABI))
	if err != nil {
		t.Fatalf("parse RequestPriceEventABI: %v", err)
	}
	ev := parsed.Events["RequestPrice"]

	requester := common.HexToAddress("0x3333333333333333333333333333333333333333")
	var identifier [32]byte
	copy(identifier[:], []byte("YES_OR_NO_QUERY"))
	timestamp := big.NewInt(1712345678)
	ancillary := []byte("q: title: Will X happen?, market_id: 999")
	currency := common.HexToAddress("0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174")
	reward := big.NewInt(10_000_000)
	finalFee := big.NewInt(500_000_000)

	data, err := ev.Inputs.NonIndexed().Pack(identifier, timestamp, ancillary, currency, reward, finalFee)
	if err != nil {
		t.Fatalf("pack event data: %v", err)
	}

	txHash := common.HexToHash("0xabcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789")
	ethLog := types.Log{
		Topics:      []common.Hash{ev.ID, common.BytesToHash(common.LeftPadBytes(requester.Bytes(), 32))},
		Data:        data,
		BlockNumber: 65432100,
		TxHash:      txHash,
	}

	got, err := DecodeRequestPriceLog(ev, ethLog)
	if err != nil {
		t.Fatalf("DecodeRequestPriceLog: %v", err)
	}
	if got.Requester != requester {
		t.Errorf("Requester = %s, want %s", got.Requester.Hex(), requester.Hex())
	}
	if got.Identifier != identifier {
		t.Errorf("Identifier mismatch")
	}
	if got.Timestamp.Cmp(timestamp) != 0 {
		t.Errorf("Timestamp = %s, want %s", got.Timestamp.String(), timestamp.String())
	}
	if !bytes.Equal(got.AncillaryData, ancillary) {
		t.Errorf("AncillaryData = %q, want %q", string(got.AncillaryData), string(ancillary))
	}
	if got.Currency != currency {
		t.Errorf("Currency = %s, want %s", got.Currency.Hex(), currency.Hex())
	}
	if got.Reward.Cmp(reward) != 0 {
		t.Errorf("Reward = %s, want %s", got.Reward.String(), reward.String())
	}
	if got.FinalFee.Cmp(finalFee) != 0 {
		t.Errorf("FinalFee = %s, want %s", got.FinalFee.String(), finalFee.String())
	}
	if got.BlockNumber != 65432100 {
		t.Errorf("BlockNumber = %d, want 65432100", got.BlockNumber)
	}
	if got.TxHash != txHash {
		t.Errorf("TxHash = %s, want %s", got.TxHash.Hex(), txHash.Hex())
	}

	// Malformed log data returns an error.
	badLog := types.Log{Topics: ethLog.Topics, Data: []byte{0x01, 0x02}}
	if _, err := DecodeRequestPriceLog(ev, badLog); err == nil {
		t.Fatal("DecodeRequestPriceLog(malformed) = nil error, want error")
	}
}

func TestTruncateAncillary(t *testing.T) {
	cases := []struct {
		data string
		max  int
		want string
	}{
		{"  hello world  ", 0, "hello world"},
		{"  hello world  ", -5, "hello world"},
		{"  hello  ", 5, "hello"},
		{"  hello  ", 10, "hello"},
		{"  hello world  ", 5, "hello..."},
	}
	for _, tc := range cases {
		if got := TruncateAncillary([]byte(tc.data), tc.max); got != tc.want {
			t.Errorf("TruncateAncillary(%q, %d) = %q, want %q", tc.data, tc.max, got, tc.want)
		}
	}
}

func TestFormatBigInt(t *testing.T) {
	if got := FormatBigInt(nil); got != "" {
		t.Errorf("FormatBigInt(nil) = %q, want empty", got)
	}
	if got := FormatBigInt(big.NewInt(0)); got != "0" {
		t.Errorf("FormatBigInt(0) = %q, want 0", got)
	}
	if got := FormatBigInt(big.NewInt(-42)); got != "-42" {
		t.Errorf("FormatBigInt(-42) = %q, want -42", got)
	}
}
