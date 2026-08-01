package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
)

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

func EncodeBase58(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	leadingZeros := 0
	for leadingZeros < len(data) && data[leadingZeros] == 0 {
		leadingZeros++
	}
	num := new(big.Int).SetBytes(data)
	radix := big.NewInt(58)
	mod := new(big.Int)
	var out []byte
	for num.Sign() > 0 {
		num.DivMod(num, radix, mod)
		out = append(out, base58Alphabet[mod.Int64()])
	}
	for i := 0; i < leadingZeros; i++ {
		out = append(out, base58Alphabet[0])
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}

func FormatTable(matches []CandidateMatch) string {
	if len(matches) == 0 {
		return "No checksum-valid Phantom wallet candidates matched.\n"
	}
	var b strings.Builder
	for i, m := range matches {
		fmt.Fprintf(&b, "Candidate #%d: %s\n", i+1, m.Mnemonic)
		for _, acct := range m.Accounts {
			fmt.Fprintf(&b, "  [%d] %-16s %s\n", acct.Index, acct.Path, acct.Address)
		}
	}
	return b.String()
}

func FormatJSON(matches []CandidateMatch) (string, error) {
	raw, err := json.MarshalIndent(matches, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw) + "\n", nil
}
