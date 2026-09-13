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
	if err != nil {
		t.Fatalf("BuildMnemonicFromEntropy failed: %v", err)
	}
	seed := MnemonicToSeed(fullPhrase, "")
	expectedAcct, err := DeriveSolanaAccount(seed, 1)
	if err != nil {
		t.Fatalf("DeriveSolanaAccount failed: %v", err)
	}

	pattern := make([]string, len(fullPhrase))
	copy(pattern, fullPhrase)
	pattern[5] = "?"

	matches, err := RecoverPhrase(pattern, wordlist, RecoveryConfig{
		AccountCount:  2,
		TargetAddress: expectedAcct.Address,
		MaxResults:    10,
	})
	if err != nil {
		t.Fatalf("RecoverPhrase returned error: %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("expected exactly 1 filtered match, got %d", len(matches))
