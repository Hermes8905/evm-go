package rpc

import (
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/ethclient"
)

// Dial trims rpcURL and dials an Ethereum JSON-RPC endpoint.
func Dial(rpcURL string) (*ethclient.Client, error) {
	url := strings.TrimSpace(rpcURL)
	if url == "" {
		return nil, fmt.Errorf("rpc URL not configured")
	}
	return ethclient.Dial(url)
}
