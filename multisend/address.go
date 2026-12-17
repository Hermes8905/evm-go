package multisend

import "github.com/ethereum/go-ethereum/common"

// MultiSendAddress is the canonical Safe MultiSend contract address.
// Deployed at the same address on all EVM chains via CREATE2.
const MultiSendAddress = "0xA238CBeb142c10Ef7Ad8442C6D1f9E89e07e7761"

// Address returns the MultiSend contract address.
func Address() common.Address {
	return common.HexToAddress(MultiSendAddress)
}
