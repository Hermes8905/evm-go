package multisend

// Transaction represents a single call in a MultiSend batch.
type Transaction struct {
	Operation uint8  // 0 = CALL, 1 = DELEGATECALL
	To        string // hex address
	Value     string // decimal or hex string
	Data      string // hex-encoded calldata
}
