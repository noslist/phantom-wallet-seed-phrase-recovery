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
