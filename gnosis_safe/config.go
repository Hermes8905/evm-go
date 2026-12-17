package gnosis_safe

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
)

// Config holds chain-specific contract addresses for Safe.
type Config struct {
	ChainID          uint64
	SafeFactoryAddr  common.Address
	SafeInitCodeHash common.Hash
}

var supportedChains = []Config{
	{
		ChainID:          137,
		SafeFactoryAddr:  common.HexToAddress("0xaacFeEa03eb1561C4e67d661e40682Bd20E3541b"),
		SafeInitCodeHash: common.HexToHash("0x2bce2127ff07fb632d16c8347c4ebf501f4841168bed00d9e6ef715ddb6fcecf"),
	},
	{
		ChainID:          80002,
		SafeFactoryAddr:  common.HexToAddress("0xaacFeEa03eb1561C4e67d661e40682Bd20E3541b"),
		SafeInitCodeHash: common.HexToHash("0x2bce2127ff07fb632d16c8347c4ebf501f4841168bed00d9e6ef715ddb6fcecf"),
	},
}

func GetConfigForChain(chainID uint64) (Config, error) {
	for _, cfg := range supportedChains {
		if cfg.ChainID == chainID {
			return cfg, nil
		}
	}
	return Config{}, fmt.Errorf("unsupported chain ID %d", chainID)
}
