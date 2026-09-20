package main

import (
	"bufio"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"strings"
)

const (
	slip10HardenedOffset = uint32(0x80000000)
	bip39WordlistSize    = 2048
)

type AccountResult struct {
	Index   uint32 `json:"index"`
	Path    string `json:"path"`
	Address string `json:"address"`
}

type CandidateMatch struct {
	Mnemonic string          `json:"mnemonic"`
	Accounts []AccountResult `json:"accounts"`
}

type RecoveryConfig struct {
	Passphrase    string
	AccountCount  uint32
	TargetAddress string
	MaxResults    int
}

func LoadWordlist(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var words []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		w := strings.TrimSpace(strings.ToLower(scanner.Text()))
		if w != "" {
			words = append(words, w)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(words) != bip39WordlistSize {
		return nil, fmt.Errorf("expected %d BIP39 words, got %d", bip39WordlistSize, len(words))
	}
	return words, nil
}

func BuildWordIndex(wordlist []string) map[string]int {
	idx := make(map[string]int, len(wordlist))
	for i, w := range wordlist {
		idx[w] = i
	}
	return idx
}

func BuildMnemonicFromEntropy(entropy []byte, wordlist []string) ([]string, error) {
	if len(wordlist) != bip39WordlistSize {
		return nil, errors.New("wordlist must contain 2048 entries")
	}
	switch len(entropy) {
	case 16, 20, 24, 28, 32:
	default:
		return nil, fmt.Errorf("invalid entropy byte length: %d", len(entropy))
	}
	csBits := len(entropy) / 4
	sum := sha256.Sum256(entropy)
	buf := make([]byte, len(entropy)+1)
	copy(buf, entropy)
	buf[len(entropy)] = sum[0]

