package uma

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

func NormalizeOutcome(raw string) (*big.Int, string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "yes", "y", "1", "true":
		return new(big.Int).SetUint64(1_000_000_000_000_000_000), "Yes", nil
	case "no", "n", "0", "false":
		return big.NewInt(0), "No", nil
	case "cancel", "unknown", "split", "50/50", "5050", "0.5":
		return new(big.Int).SetUint64(500_000_000_000_000_000), "Unknown", nil
	default:
		return nil, "", fmt.Errorf("outcome must be one of Yes, No, or Unknown/Cancel")
	}
}

func GetRequiredBond(req OptimisticRequest) *big.Int {
	total := big.NewInt(0)
	if req.FinalFee != nil {
		total.Add(total, req.FinalFee)
	}
	if req.RequestSettings.Bond != nil {
		total.Add(total, req.RequestSettings.Bond)
	}
	return total
}

func maxUint256() *big.Int {
	n := new(big.Int).Lsh(big.NewInt(1), 256)
	return n.Sub(n, big.NewInt(1))
}

func LoadAdapterOracle(ctx context.Context, client *ethclient.Client, adapter common.Address) (common.Address, error) {
	parsedABI, err := abi.JSON(strings.NewReader(AdapterOracleABI))
	if err != nil {
		return common.Address{}, err
	}
	calldata, err := parsedABI.Pack("optimisticOracle")
	if err != nil {
		return common.Address{}, err
	}
	result, err := client.CallContract(ctx, ethereum.CallMsg{To: &adapter, Data: calldata}, nil)
	if err != nil {
		return common.Address{}, err
	}
	values, err := parsedABI.Unpack("optimisticOracle", result)
	if err != nil {
		return common.Address{}, err
	}
	if len(values) != 1 {
		return common.Address{}, fmt.Errorf("unexpected optimisticOracle result")
	}
	addr, ok := values[0].(common.Address)
	if !ok {
		return common.Address{}, fmt.Errorf("unexpected optimisticOracle type %T", values[0])
	}
	return addr, nil
}

func LoadWhitelistStatus(
	ctx context.Context,
	client *ethclient.Client,
	oracle common.Address,
	requester common.Address,
	identifier [32]byte,
	ancillaryData []byte,
) (bool, []common.Address, common.Address, error) {
	parsedABI, err := abi.JSON(strings.NewReader(RequestPriceEventABI))
	if err != nil {
		return false, nil, common.Address{}, err
	}

	defaultVals, err := callABI(ctx, client, oracle, parsedABI, "defaultProposerWhitelist")
	if err != nil {
		return false, nil, common.Address{}, err
	}
	defaultWhitelist, ok := defaultVals[0].(common.Address)
	if !ok {
		return false, nil, common.Address{}, fmt.Errorf("unexpected default whitelist type %T", defaultVals[0])
	}

	values, err := callABI(ctx, client, oracle, parsedABI, "getProposerWhitelistWithEnforcementStatus", requester, identifier, ancillaryData)
	if err != nil {
		return false, nil, common.Address{}, err
	}
	enforced, ok := values[0].(bool)
	if !ok {
		return false, nil, common.Address{}, fmt.Errorf("unexpected enforcement type %T", values[0])
	}
	allowed, ok := values[1].([]common.Address)
	if !ok {
		return false, nil, common.Address{}, fmt.Errorf("unexpected allowed proposers type %T", values[1])
	}
	return enforced, allowed, defaultWhitelist, nil
}

func needsAllowance(
	ctx context.Context,
	client *ethclient.Client,
	token common.Address,
	owner common.Address,
	spender common.Address,
	required *big.Int,
) (bool, error) {
	if required == nil || required.Sign() <= 0 {
		return false, nil
	}
	parsedABI, err := abi.JSON(strings.NewReader(ERC20AllowanceABI))
	if err != nil {
		return false, err
	}
	calldata, err := parsedABI.Pack("allowance", owner, spender)
	if err != nil {
		return false, err
	}
	result, err := client.CallContract(ctx, ethereum.CallMsg{To: &token, Data: calldata}, nil)
	if err != nil {
		return false, err
	}
	values, err := parsedABI.Unpack("allowance", result)
	if err != nil {
		return false, err
	}
	if len(values) != 1 {
		return false, fmt.Errorf("unexpected allowance result")
	}
	allowance, ok := values[0].(*big.Int)
	if !ok {
		return false, fmt.Errorf("unexpected allowance type %T", values[0])
	}
	return allowance.Cmp(required) < 0, nil
}

func buildERC20ApproveCalldata(spender common.Address, amount *big.Int) ([]byte, error) {
	parsedABI, err := abi.JSON(strings.NewReader(ERC20AllowanceABI))
	if err != nil {
		return nil, err
	}
	return parsedABI.Pack("approve", spender, amount)
}

func buildOracleProposePriceCalldata(
	requester common.Address,
	identifier [32]byte,
	timestamp *big.Int,
	ancillaryData []byte,
	price *big.Int,
) ([]byte, error) {
	parsedABI, err := abi.JSON(strings.NewReader(OptimisticOracleABI))
	if err != nil {
		return nil, err
	}
	return parsedABI.Pack("proposePrice", requester, identifier, timestamp, ancillaryData, price)
}

func callABI(ctx context.Context, client *ethclient.Client, to common.Address, parsed abi.ABI, method string, args ...interface{}) ([]interface{}, error) {
	calldata, err := parsed.Pack(method, args...)
	if err != nil {
		return nil, err
	}
	result, err := client.CallContract(ctx, ethereum.CallMsg{To: &to, Data: calldata}, nil)
	if err != nil {
		return nil, err
	}
	return parsed.Unpack(method, result)
}

func DecodeRequestPriceLog(eventDef abi.Event, ethLog types.Log) (*PriceRequestEvent, error) {
	values, err := eventDef.Inputs.NonIndexed().Unpack(ethLog.Data)
	if err != nil {
		return nil, err
	}
	if len(values) != 6 {
		return nil, fmt.Errorf("unexpected RequestPrice value count: %d", len(values))
	}
	identifier, ok := values[0].([32]byte)
	if !ok {
		return nil, fmt.Errorf("unexpected identifier type %T", values[0])
	}
	timestamp, ok := values[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected timestamp type %T", values[1])
	}
	ancillaryData, ok := values[2].([]byte)
	if !ok {
		return nil, fmt.Errorf("unexpected ancillaryData type %T", values[2])
	}
	currency, ok := values[3].(common.Address)
	if !ok {
		return nil, fmt.Errorf("unexpected currency type %T", values[3])
	}
	reward, ok := values[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected reward type %T", values[4])
	}
	finalFee, ok := values[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected finalFee type %T", values[5])
	}

	return &PriceRequestEvent{
		Requester:     common.BytesToAddress(ethLog.Topics[1].Bytes()[12:]),
		Identifier:    identifier,
		Timestamp:     timestamp,
		AncillaryData: ancillaryData,
		Currency:      currency,
		Reward:        reward,
		FinalFee:      finalFee,
		BlockNumber:   ethLog.BlockNumber,
		TxHash:        ethLog.TxHash,
	}, nil
}

func TruncateAncillary(data []byte, max int) string {
	text := strings.TrimSpace(string(data))
	if max <= 0 || len(text) <= max {
		return text
	}
	return text[:max] + "..."
}

func FormatBigInt(v *big.Int) string {
	if v == nil {
		return ""
	}
	return v.String()
}
