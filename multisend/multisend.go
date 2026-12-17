package multisend

import (
	"bytes"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

const multiSendABI = `[{"inputs":[{"name":"transactions","type":"bytes"}],"name":"multiSend","outputs":[],"stateMutability":"payable","type":"function"}]`

// Encode packs multiple transactions into a single MultiSend calldata.
func Encode(txs []Transaction) ([]byte, error) {
	if len(txs) == 0 {
		return nil, fmt.Errorf("no transactions to encode")
	}

	var packed bytes.Buffer
	for _, tx := range txs {
		op := tx.Operation
		data := common.FromHex(tx.Data)
		packed.WriteByte(op)
		packed.Write(common.HexToAddress(tx.To).Bytes())
		val := parseValue(tx.Value)
		valBytes := make([]byte, 32)
		val.FillBytes(valBytes)
		packed.Write(valBytes)
		dataLen := big.NewInt(int64(len(data)))
		lenBytes := make([]byte, 32)
		dataLen.FillBytes(lenBytes)
		packed.Write(lenBytes)
		packed.Write(data)
	}

	parsedABI, err := abi.JSON(strings.NewReader(multiSendABI))
	if err != nil {
		return nil, fmt.Errorf("parse MultiSend ABI: %w", err)
	}
	return parsedABI.Pack("multiSend", packed.Bytes())
}

func parseValue(s string) *big.Int {
	s = strings.TrimSpace(s)
	if s == "" || s == "0" || s == "0x0" || s == "0x00" {
		return big.NewInt(0)
	}
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		v, _ := new(big.Int).SetString(s[2:], 16)
		if v != nil {
			return v
		}
	}
	v, _ := new(big.Int).SetString(s, 10)
	if v != nil {
		return v
	}
	return big.NewInt(0)
}
