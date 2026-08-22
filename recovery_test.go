package main

import (
	"fmt"
	"strings"
	"testing"
)

func buildSyntheticWordlist() []string {
	out := make([]string, bip39WordlistSize)
	for i := 0; i < bip39WordlistSize; i++ {
		out[i] = fmt.Sprintf("word%04d", i)
	}
	return out
}

func TestRecoverSingleMissingWordAndTargetFilter(t *testing.T) {
	wordlist := buildSyntheticWordlist()
	entropy := make([]byte, 16)
	for i := range entropy {
		entropy[i] = byte(i*7 + 3)
	}
	fullPhrase, err := BuildMnemonicFromEntropy(entropy, wordlist)
