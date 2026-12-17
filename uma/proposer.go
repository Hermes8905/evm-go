package uma

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

const (
	DefaultProposalBlockRadius    = 5000
	DefaultProposalLookbackBlocks = 20000
)

// ProposerConfig holds explicit connection, signer, and log-search parameters for Proposer.
type ProposerConfig struct {
	RPCURL         string
	PrivateKey     *ecdsa.PrivateKey
	PrivateKeyHex  string
	BlockRadius    int // Half-window around CreatedAt; 0 uses DefaultProposalBlockRadius (5000).
	LookbackBlocks int // Fallback lookback from head; 0 uses DefaultProposalLookbackBlocks (20000).
}

type ProposalMarket struct {
	ID          string
	ConditionID string
	Question    string
	Description string
	ResolvedBy  string
	CreatedAt   string
}

type ProposalStatus struct {
	ExecutionMode           string
	Action                  ProposalAction
	Outcome                 string
	RequesterAddress        string
	OracleAddress           string
	SubmittedTxHash         string
	RequestTimestamp        string
	AncillaryDataPreview    string
	CurrencyAddress         string
	ProposalBond            string
	FinalFee                string
	RequiredBond            string
	ProposalSubmitted       bool
	AlreadyProposed         bool
	ChallengeEndsAt         time.Time
	ChallengeRemaining      time.Duration
	WhitelistEnforced       bool
	AllowedProposerCount    int
	DefaultWhitelistAddress string
}

type Proposer struct {
	client         *Client
	blockRadius    int
	lookbackBlocks int
}

// NewProposer creates a Proposer from explicit configuration without reading environment variables.
func NewProposer(cfg ProposerConfig) (*Proposer, error) {
	radius, lookback, err := resolveSearchConfig(cfg.BlockRadius, cfg.LookbackBlocks)
	if err != nil {
		return nil, err
	}
	client, err := NewClient(ClientConfig{
		RPCURL:        cfg.RPCURL,
		PrivateKey:    cfg.PrivateKey,
		PrivateKeyHex: cfg.PrivateKeyHex,
	})
	if err != nil {
		return nil, err
	}
	return &Proposer{
		client:         client,
		blockRadius:    radius,
		lookbackBlocks: lookback,
	}, nil
}

func resolveSearchConfig(blockRadius, lookbackBlocks int) (int, int, error) {
	if blockRadius < 0 {
		return 0, 0, fmt.Errorf("block radius must be > 0")
	}
	if blockRadius == 0 {
		blockRadius = DefaultProposalBlockRadius
	}
	if lookbackBlocks < 0 {
		return 0, 0, fmt.Errorf("lookback blocks must be > 0")
	}
	if lookbackBlocks == 0 {
		lookbackBlocks = DefaultProposalLookbackBlocks
	}
	return blockRadius, lookbackBlocks, nil
}

func (p *Proposer) effectiveBlockRadius() uint64 {
	if p.blockRadius > 0 {
		return uint64(p.blockRadius)
	}
	return DefaultProposalBlockRadius
}

func (p *Proposer) effectiveLookbackBlocks() uint64 {
	if p.lookbackBlocks > 0 {
		return uint64(p.lookbackBlocks)
	}
	return DefaultProposalLookbackBlocks
}

func blockWindowAround(blockAtTime, radius, head uint64) (uint64, uint64) {
	var fromBlock uint64
	if radius < blockAtTime {
		fromBlock = blockAtTime - radius
	}
	toBlock := blockAtTime + radius
	if toBlock > head {
		toBlock = head
	}
	return fromBlock, toBlock
}

func fallbackLookbackWindow(head, lookback uint64) (uint64, uint64) {
	var fromBlock uint64
	if lookback < head {
		fromBlock = head - lookback
	}
	return fromBlock, head
}

func (p *Proposer) Close() {
	if p.client != nil {
		p.client.Close()
	}
}

func (p *Proposer) ProposeMarketOutcome(market ProposalMarket, outcome string) (*ProposalStatus, error) {
	requester := common.HexToAddress(strings.TrimSpace(market.ResolvedBy))
	if requester == (common.Address{}) {
		return nil, fmt.Errorf("market %s does not expose resolvedBy", market.ConditionID)
	}

	ctx := context.Background()
	ethClient := p.client.EthClient()

	oracle, err := LoadAdapterOracle(ctx, ethClient, requester)
	if err != nil {
		return nil, fmt.Errorf("load resolver oracle for %s: %w", requester.Hex(), err)
	}
	log.Printf("resolved proposer target: market_id=%s requester=%s oracle=%s", market.ID, requester.Hex(), oracle.Hex())

	reqEvent, err := p.findPriceRequest(ctx, oracle, requester, market)
	if err != nil {
		return nil, err
	}
	log.Printf("matched RequestPrice: tx=%s block=%d timestamp=%s", reqEvent.TxHash.Hex(), reqEvent.BlockNumber, reqEvent.Timestamp.String())

	reqState, err := p.client.GetRequest(ctx, RequestParams{
		Oracle:        oracle,
		Requester:     requester,
		Identifier:    reqEvent.Identifier,
		Timestamp:     reqEvent.Timestamp,
		AncillaryData: reqEvent.AncillaryData,
	})
	if err != nil {
		return nil, fmt.Errorf("load optimistic oracle request: %w", err)
	}

	status := &ProposalStatus{
		ExecutionMode:        "direct",
		Action:               ActionPending,
		RequesterAddress:     requester.Hex(),
		OracleAddress:        oracle.Hex(),
		RequestTimestamp:     reqEvent.Timestamp.String(),
		AncillaryDataPreview: TruncateAncillary(reqEvent.AncillaryData, 180),
		CurrencyAddress:      reqEvent.Currency.Hex(),
		ProposalBond:         FormatBigInt(reqState.RequestSettings.Bond),
		FinalFee:             FormatBigInt(reqState.FinalFee),
		RequiredBond:         FormatBigInt(GetRequiredBond(*reqState)),
	}

	if reqState.ExpirationTime != nil && reqState.ExpirationTime.Sign() > 0 {
		status.ChallengeEndsAt = time.Unix(reqState.ExpirationTime.Int64(), 0).UTC()
		status.ChallengeRemaining = time.Until(status.ChallengeEndsAt)
		if status.ChallengeRemaining < 0 {
			status.ChallengeRemaining = 0
		}
	}

	if reqState.Proposer != (common.Address{}) {
		status.AlreadyProposed = true
		status.Action = ActionPending
		return status, nil
	}

	enforced, allowed, defaultWhitelist, err := LoadWhitelistStatus(ctx, ethClient, oracle, requester, reqEvent.Identifier, reqEvent.AncillaryData)
	if err == nil {
		status.WhitelistEnforced = enforced
		status.AllowedProposerCount = len(allowed)
		status.DefaultWhitelistAddress = defaultWhitelist.Hex()
		log.Printf("whitelist status: enforced=%t allowed=%d default=%s", enforced, len(allowed), defaultWhitelist.Hex())
	}

	price, normalizedOutcome, err := NormalizeOutcome(outcome)
	if err != nil {
		return nil, err
	}
	status.Outcome = normalizedOutcome

	txHash, err := p.client.ProposePrice(ctx, ProposePriceRequest{
		Oracle:        oracle,
		Requester:     requester,
		Identifier:    reqEvent.Identifier,
		Timestamp:     reqEvent.Timestamp,
		AncillaryData: reqEvent.AncillaryData,
		Price:         price,
		Currency:      reqEvent.Currency,
	})
	if err != nil {
		return status, err
	}

	status.Action = ActionSubmitted
	status.ProposalSubmitted = true
	status.SubmittedTxHash = txHash.Hex()
	return status, nil
}

func (p *Proposer) findPriceRequest(ctx context.Context, oracle common.Address, requester common.Address, market ProposalMarket) (*PriceRequestEvent, error) {
	ethClient := p.client.EthClient()
	head, err := ethClient.BlockNumber(ctx)
	if err != nil {
		return nil, fmt.Errorf("load latest block: %w", err)
	}

	fromBlock := uint64(0)
	toBlock := head
	if createdAt := strings.TrimSpace(market.CreatedAt); createdAt != "" {
		t, err := time.Parse(time.RFC3339Nano, createdAt)
		if err == nil {
			blockAtTime, err := p.findBlockNearTime(ctx, t.UTC())
			if err == nil {
				fromBlock, toBlock = blockWindowAround(blockAtTime, p.effectiveBlockRadius(), head)
				log.Printf("request search window from createdAt: created_at=%s block=%d range=[%d,%d]", t.UTC().Format(time.RFC3339), blockAtTime, fromBlock, toBlock)
			}
		}
	}
	if fromBlock == 0 && toBlock == head {
		fromBlock, toBlock = fallbackLookbackWindow(head, p.effectiveLookbackBlocks())
		log.Printf("request search window fallback: range=[%d,%d]", fromBlock, toBlock)
	}

	parsedABI, err := abi.JSON(strings.NewReader(RequestPriceEventABI))
	if err != nil {
		return nil, fmt.Errorf("parse request price event ABI: %w", err)
	}
	eventDef := parsedABI.Events["RequestPrice"]

	requesterTopic := common.BytesToHash(common.LeftPadBytes(requester.Bytes(), 32))
	logs, err := p.filterLogsChunked(ctx, oracle, eventDef.ID, requesterTopic, fromBlock, toBlock)
	if err != nil {
		return nil, fmt.Errorf("filter RequestPrice logs: %w", err)
	}

	if entry := matchPriceRequestLog(eventDef, logs, market); entry != nil {
		return entry, nil
	}

	return nil, fmt.Errorf("no RequestPrice log found for requester %s market_id=%s question=%q in block range [%d,%d]", requester.Hex(), market.ID, market.Question, fromBlock, toBlock)
}

func matchPriceRequestLog(eventDef abi.Event, logs []types.Log, market ProposalMarket) *PriceRequestEvent {
	marketIDNeedle := ""
	if strings.TrimSpace(market.ID) != "" {
		marketIDNeedle = "market_id: " + strings.TrimSpace(market.ID)
	}
	questionNeedle := strings.TrimSpace(market.Question)

	for i := len(logs) - 1; i >= 0; i-- {
		entry, err := DecodeRequestPriceLog(eventDef, logs[i])
		if err != nil {
			continue
		}
		ancillaryText := string(entry.AncillaryData)
		if marketIDNeedle != "" && strings.Contains(ancillaryText, marketIDNeedle) {
			return entry
		}
		if questionNeedle != "" && strings.Contains(ancillaryText, questionNeedle) {
			return entry
		}
	}
	return nil
}

func (p *Proposer) filterLogsChunked(
	ctx context.Context,
	oracle common.Address,
	eventID common.Hash,
	requesterTopic common.Hash,
	fromBlock uint64,
	toBlock uint64,
) ([]types.Log, error) {
	const maxRange uint64 = 10
	ethClient := p.client.EthClient()

	allLogs := make([]types.Log, 0)
	log.Printf("scanning RequestPrice logs: oracle=%s range=[%d,%d] chunk=%d", oracle.Hex(), fromBlock, toBlock, maxRange)
	for start := fromBlock; start <= toBlock; {
		end := start + maxRange - 1
		if end > toBlock {
			end = toBlock
		}
		logs, err := ethClient.FilterLogs(ctx, ethereum.FilterQuery{
			FromBlock: new(big.Int).SetUint64(start),
			ToBlock:   new(big.Int).SetUint64(end),
			Addresses: []common.Address{oracle},
			Topics:    [][]common.Hash{{eventID}, {requesterTopic}},
		})
		if err != nil {
			return nil, err
		}
		allLogs = append(allLogs, logs...)
		if end == ^uint64(0) || end == toBlock {
			break
		}
		start = end + 1
	}
	return allLogs, nil
}

func (p *Proposer) findBlockNearTime(ctx context.Context, target time.Time) (uint64, error) {
	ethClient := p.client.EthClient()
	latest, err := ethClient.BlockNumber(ctx)
	if err != nil {
		return 0, err
	}
	low := uint64(0)
	high := latest
	for low < high {
		mid := low + (high-low)/2
		header, err := ethClient.HeaderByNumber(ctx, new(big.Int).SetUint64(mid))
		if err != nil {
			return 0, err
		}
		headerTime := time.Unix(int64(header.Time), 0).UTC()
		if headerTime.Before(target) {
			low = mid + 1
		} else {
			high = mid
		}
	}
	return low, nil
}
