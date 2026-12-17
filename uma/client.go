package uma

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/Hermes8905/evm-go/multisend"
)

// ClientConfig holds explicit RPC and signing settings for Client.
type ClientConfig struct {
	RPCURL        string
	PrivateKey    *ecdsa.PrivateKey
	PrivateKeyHex string
}

type Client struct {
	client     *ethclient.Client
	privateKey *ecdsa.PrivateKey
	chainID    *big.Int
	address    common.Address
}

// NewClient dials the configured RPC endpoint and initializes a UMA Client.
func NewClient(cfg ClientConfig) (*Client, error) {
	rpcURL := strings.TrimSpace(cfg.RPCURL)
	if rpcURL == "" {
		return nil, fmt.Errorf("rpc URL not configured")
	}

	privateKey, err := resolvePrivateKey(cfg)
	if err != nil {
		return nil, err
	}

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("connect RPC: %w", err)
	}

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("get chain ID: %w", err)
	}

	return &Client{
		client:     client,
		privateKey: privateKey,
		chainID:    chainID,
		address:    crypto.PubkeyToAddress(privateKey.PublicKey),
	}, nil
}

func resolvePrivateKey(cfg ClientConfig) (*ecdsa.PrivateKey, error) {
	if cfg.PrivateKey != nil {
		return cfg.PrivateKey, nil
	}
	privateKeyHex := strings.TrimSpace(cfg.PrivateKeyHex)
	if privateKeyHex == "" {
		return nil, fmt.Errorf("private key not configured")
	}
	privateKeyHex = strings.TrimPrefix(strings.TrimPrefix(privateKeyHex, "0x"), "0X")
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}
	return privateKey, nil
}

func (c *Client) Close() {
	if c.client != nil {
		c.client.Close()
	}
}

func (c *Client) EthClient() *ethclient.Client {
	return c.client
}

func (c *Client) ProposePrice(ctx context.Context, req ProposePriceRequest) (common.Hash, error) {
	reqState, err := c.GetRequest(ctx, RequestParams{
		Oracle:        req.Oracle,
		Requester:     req.Requester,
		Identifier:    req.Identifier,
		Timestamp:     req.Timestamp,
		AncillaryData: req.AncillaryData,
	})
	if err != nil {
		return common.Hash{}, fmt.Errorf("get request state: %w", err)
	}

	proposeCalldata, err := buildOracleProposePriceCalldata(req.Requester, req.Identifier, req.Timestamp, req.AncillaryData, req.Price)
	if err != nil {
		return common.Hash{}, fmt.Errorf("build propose calldata: %w", err)
	}

	bond := GetRequiredBond(*reqState)
	approvalNeeded, err := needsAllowance(ctx, c.client, req.Currency, c.address, req.Oracle, bond)
	if err != nil {
		return common.Hash{}, fmt.Errorf("check allowance: %w", err)
	}

	if approvalNeeded {
		approveCalldata, err := buildERC20ApproveCalldata(req.Oracle, maxUint256())
		if err != nil {
			return common.Hash{}, fmt.Errorf("build approve calldata: %w", err)
		}

		msTxs := []multisend.Transaction{
			{Operation: 0, To: req.Currency.Hex(), Value: "0", Data: "0x" + hex.EncodeToString(approveCalldata)},
			{Operation: 0, To: req.Oracle.Hex(), Value: "0", Data: "0x" + hex.EncodeToString(proposeCalldata)},
		}
		packedCalldata, err := multisend.Encode(msTxs)
		if err != nil {
			return common.Hash{}, fmt.Errorf("encode multisend: %w", err)
		}

		log.Printf("submit UMA proposal via multisend: requester=%s oracle=%s sender=%s timestamp=%s", req.Requester.Hex(), req.Oracle.Hex(), c.address.Hex(), req.Timestamp.String())
		return c.sendTransaction(ctx, multisend.Address(), packedCalldata)
	}

	log.Printf("submit UMA proposal direct: requester=%s oracle=%s sender=%s timestamp=%s", req.Requester.Hex(), req.Oracle.Hex(), c.address.Hex(), req.Timestamp.String())
	return c.sendTransaction(ctx, req.Oracle, proposeCalldata)
}

func (c *Client) GetRequest(ctx context.Context, params RequestParams) (*OptimisticRequest, error) {
	parsedABI, err := abi.JSON(strings.NewReader(OptimisticOracleABI))
	if err != nil {
		return nil, err
	}
	calldata, err := parsedABI.Pack("getRequest", params.Requester, params.Identifier, params.Timestamp, params.AncillaryData)
	if err != nil {
		return nil, err
	}
	result, err := c.client.CallContract(ctx, ethereum.CallMsg{To: &params.Oracle, Data: calldata}, nil)
	if err != nil {
		return nil, err
	}
	values, err := parsedABI.Unpack("getRequest", result)
	if err != nil {
		return nil, err
	}
	if len(values) != 1 {
		return nil, fmt.Errorf("unexpected getRequest result count: %d", len(values))
	}
	return abi.ConvertType(values[0], new(OptimisticRequest)).(*OptimisticRequest), nil
}

func (c *Client) sendTransaction(ctx context.Context, to common.Address, data []byte) (common.Hash, error) {
	nonce, err := c.client.PendingNonceAt(ctx, c.address)
	if err != nil {
		return common.Hash{}, fmt.Errorf("get nonce: %w", err)
	}
	gasPrice, err := c.client.SuggestGasPrice(ctx)
	if err != nil {
		return common.Hash{}, fmt.Errorf("gas price: %w", err)
	}
	gasLimit, err := c.client.EstimateGas(ctx, ethereum.CallMsg{
		From: c.address,
		To:   &to,
		Data: data,
	})
	if err != nil {
		return common.Hash{}, fmt.Errorf("estimate gas: %w", err)
	}

	tx := types.NewTransaction(nonce, to, big.NewInt(0), gasLimit, gasPrice, data)
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(c.chainID), c.privateKey)
	if err != nil {
		return common.Hash{}, fmt.Errorf("sign tx: %w", err)
	}
	if err := c.client.SendTransaction(ctx, signedTx); err != nil {
		return common.Hash{}, fmt.Errorf("send tx: %w", err)
	}
	log.Printf("tx submitted hash=%s nonce=%d", signedTx.Hash().Hex(), nonce)
	return signedTx.Hash(), nil
}
