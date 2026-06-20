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
