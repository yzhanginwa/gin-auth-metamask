package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

// GenerateNonce creates a random nonce string
func GenerateNonce() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// CreateMessage creates the message that should be signed
func CreateMessage(nonce string) string {
	return fmt.Sprintf("Sign this message to authenticate with your wallet:\n\nNonce: %s", nonce)
}

// VerifySignature verifies that a signature was created by the given address
func VerifySignature(address, message, signature string) (bool, error) {
	// Decode the signature
	sig, err := hexutil.Decode(signature)
	if err != nil {
		return false, fmt.Errorf("failed to decode signature: %w", err)
	}

	// MetaMask adds 27 to the recovery id, we need to subtract it
	if sig[64] >= 27 {
		sig[64] -= 27
	}

	// Create the hash of the message with Ethereum prefix
	messageHash := crypto.Keccak256Hash([]byte(fmt.Sprintf("\x19Ethereum Signed Message:\n%d%s", len(message), message)))

	// Recover the public key from the signature
	pubKey, err := crypto.SigToPub(messageHash.Bytes(), sig)
	if err != nil {
		return false, fmt.Errorf("failed to recover public key: %w", err)
	}

	// Get the address from the public key
	recoveredAddress := crypto.PubkeyToAddress(*pubKey)

	// Compare addresses (case-insensitive)
	expectedAddress := common.HexToAddress(address)

	return recoveredAddress.Hex() == expectedAddress.Hex(), nil
}
