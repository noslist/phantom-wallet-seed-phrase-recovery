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
	}
	wantJoined := strings.Join(fullPhrase, " ")
	if matches[0].Mnemonic != wantJoined {
		t.Fatalf("recovered phrase mismatch: got %q, want %q", matches[0].Mnemonic, wantJoined)
	}
	if matches[0].Accounts[1].Path != "m/44'/501'/1'/0'" {
		t.Fatalf("unexpected derivation path: %s", matches[0].Accounts[1].Path)
	}
}

func TestVerify24WordChecksumAndFormatting(t *testing.T) {
	wordlist := buildSyntheticWordlist()
	entropy := make([]byte, 32)
	for i := range entropy {
		entropy[i] = byte(255 - i*5)
	}
	words, err := BuildMnemonicFromEntropy(entropy, wordlist)
	if err != nil {
		t.Fatalf("BuildMnemonicFromEntropy 24-word failed: %v", err)
	}
	if len(words) != 24 {
		t.Fatalf("expected 24 words, got %d", len(words))
	}
	idx := BuildWordIndex(wordlist)
	ok, err := VerifyMnemonic(words, idx)
	if err != nil || !ok {
		t.Fatalf("expected valid 24-word checksum, ok=%v err=%v", ok, err)
	}

	tampered := make([]string, len(words))
	copy(tampered, words)
	if tampered[23] == wordlist[0] {
		tampered[23] = wordlist[1]
	} else {
		tampered[23] = wordlist[0]
	}
	ok, err = VerifyMnemonic(tampered, idx)
	if err != nil {
		t.Fatalf("unexpected error on tampered phrase: %v", err)
	}
	if ok {
		t.Fatalf("expected tampered checksum to fail")
	}

	matches, err := RecoverPhrase(words, wordlist, RecoveryConfig{AccountCount: 1})
	if err != nil || len(matches) != 1 {
		t.Fatalf("exact 24-word verification failed: len=%d err=%v", len(matches), err)
	}
	jsonOut, err := FormatJSON(matches)
	if err != nil || !strings.Contains(jsonOut, matches[0].Accounts[0].Address) {
		t.Fatalf("FormatJSON missing derived Solana address: err=%v", err)
	}
}
