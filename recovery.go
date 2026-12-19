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

	wordCount := (len(entropy)*8 + csBits) / 11
	out := make([]string, wordCount)
	for w := 0; w < wordCount; w++ {
		val := 0
		for b := 0; b < 11; b++ {
			pos := w*11 + b
			bit := (int(buf[pos/8]) >> (7 - (pos % 8))) & 1
			val = (val << 1) | bit
		}
		out[w] = wordlist[val]
	}
	return out, nil
}

func VerifyMnemonic(words []string, wordIndex map[string]int) (bool, error) {
	n := len(words)
	switch n {
	case 12, 15, 18, 21, 24:
	default:
		return false, fmt.Errorf("unsupported mnemonic word count: %d", n)
	}
	totalBits := n * 11
	csBits := n / 3
	entBytes := (totalBits - csBits) / 8
	buf := make([]byte, (totalBits+7)/8)

	for w, word := range words {
		idx, ok := wordIndex[word]
		if !ok {
			return false, fmt.Errorf("unknown BIP39 word at position %d: %q", w+1, word)
		}
		for b := 0; b < 11; b++ {
			if ((idx >> (10 - b)) & 1) == 1 {
				pos := w*11 + b
				buf[pos/8] |= 1 << (7 - (pos % 8))
			}
		}
	}
	sum := sha256.Sum256(buf[:entBytes])
	expectedCS := sum[0] >> (8 - csBits)
	actualCS := buf[entBytes] >> (8 - csBits)
	return actualCS == expectedCS, nil
}

func pbkdf2SHA512(phrase, salt []byte, iter, keyLen int) []byte {
	prf := func(key, data []byte) []byte {
		mac := hmac.New(sha512.New, key)
		mac.Write(data)
		return mac.Sum(nil)
	}
	hashLen := sha512.Size
	blocks := (keyLen + hashLen - 1) / hashLen
	out := make([]byte, 0, blocks*hashLen)
	saltBlock := make([]byte, len(salt)+4)
	copy(saltBlock, salt)

	for block := 1; block <= blocks; block++ {
		binary.BigEndian.PutUint32(saltBlock[len(salt):], uint32(block))
		u := prf(phrase, saltBlock)
		t := make([]byte, hashLen)
		copy(t, u)
		for i := 1; i < iter; i++ {
			u = prf(phrase, u)
			for j := 0; j < hashLen; j++ {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

func MnemonicToSeed(words []string, passphrase string) []byte {
	sentence := []byte(strings.Join(words, " "))
	salt := []byte("mnemonic" + passphrase)
	return pbkdf2SHA512(sentence, salt, 2048, 64)
}

func DeriveSolanaAccount(seed []byte, accountIndex uint32) (AccountResult, error) {
	if len(seed) != 64 {
		return AccountResult{}, errors.New("BIP39 seed must be 64 bytes")
	}
	mac := hmac.New(sha512.New, []byte("ed25519 seed"))
	mac.Write(seed)
	sum := mac.Sum(nil)
	key := sum[:32]
	chainCode := sum[32:]

	segments := []uint32{44, 501, accountIndex, 0}
	buf := make([]byte, 37)
	for _, seg := range segments {
		buf[0] = 0x00
		copy(buf[1:33], key)
		binary.BigEndian.PutUint32(buf[33:37], seg|slip10HardenedOffset)
		childMAC := hmac.New(sha512.New, chainCode)
		childMAC.Write(buf)
		childSum := childMAC.Sum(nil)
		key = childSum[:32]
		chainCode = childSum[32:]
	}

	signingKey := ed25519.NewKeyFromSeed(key)
	pubKey := signingKey.Public().(ed25519.PublicKey)
	return AccountResult{
		Index:   accountIndex,
		Path:    fmt.Sprintf("m/44'/501'/%d'/0'", accountIndex),
		Address: EncodeBase58(pubKey),
	}, nil
}

func ParsePattern(raw string) []string {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(raw)))
	return fields
}

func RecoverPhrase(pattern []string, wordlist []string, cfg RecoveryConfig) ([]CandidateMatch, error) {
	if len(pattern) != 12 && len(pattern) != 24 {
		return nil, fmt.Errorf("phantom recovery requires 12 or 24 words, got %d", len(pattern))
	}
	if len(wordlist) != bip39WordlistSize {
		return nil, fmt.Errorf("wordlist must have %d entries", bip39WordlistSize)
	}
	wordIndex := BuildWordIndex(wordlist)
	var missing []int
	working := make([]string, len(pattern))
	for i, w := range pattern {
		working[i] = w
		if w == "?" {
			missing = append(missing, i)
			continue
		}
		if _, ok := wordIndex[w]; !ok {
			return nil, fmt.Errorf("word %d (%q) not present in BIP39 wordlist", i+1, w)
		}
	}
	if len(missing) > 2 {
		return nil, fmt.Errorf("at most 2 wildcard (?) slots supported, got %d", len(missing))
	}

	acctCount := cfg.AccountCount
	if acctCount == 0 {
		acctCount = 1
	}
	maxRes := cfg.MaxResults
	if maxRes <= 0 {
		maxRes = 25
	}

	var results []CandidateMatch
	evaluate := func() error {
		ok, err := VerifyMnemonic(working, wordIndex)
		if err != nil || !ok {
			return err
		}
		seed := MnemonicToSeed(working, cfg.Passphrase)
		accts := make([]AccountResult, 0, acctCount)
		matchedTarget := cfg.TargetAddress == ""
		for idx := uint32(0); idx < acctCount; idx++ {
			acct, err := DeriveSolanaAccount(seed, idx)
			if err != nil {
				return err
			}
			if cfg.TargetAddress != "" && acct.Address == cfg.TargetAddress {
				matchedTarget = true
			}
			accts = append(accts, acct)
		}
		if matchedTarget {
			results = append(results, CandidateMatch{
				Mnemonic: strings.Join(working, " "),
				Accounts: accts,
			})
		}
		return nil
	}

	switch len(missing) {
	case 0:
		if err := evaluate(); err != nil {
			return nil, err
		}
	case 1:
		pos := missing[0]
		for _, cand := range wordlist {
			working[pos] = cand
			if err := evaluate(); err != nil {
				return nil, err
			}
			if len(results) >= maxRes {
				break
			}
		}
	case 2:
		p0, p1 := missing[0], missing[1]
		for _, c0 := range wordlist {
			working[p0] = c0
			for _, c1 := range wordlist {
				working[p1] = c1
				if err := evaluate(); err != nil {
					return nil, err
				}
				if len(results) >= maxRes {
					return results, nil
				}
			}
		}
	}
	return results, nil
}
