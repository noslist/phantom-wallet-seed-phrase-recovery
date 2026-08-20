package main

import (
	"flag"
	"fmt"
	"os"
)

func runCLI(args []string) int {
	fs := flag.NewFlagSet("phantom-wallet-seed", flag.ContinueOnError)
	wordlistPath := fs.String("wordlist", "bip39-english.txt", "path to 2048-line BIP39 wordlist file")
	phraseRaw := fs.String("phrase", "", "12 or 24 word mnemonic pattern with ? for missing slots")
	passphrase := fs.String("passphrase", "", "optional BIP39 extension passphrase")
	accounts := fs.Uint("accounts", 3, "number of Solana SLIP-0010 accounts to derive")
	target := fs.String("target", "", "optional Solana Base58 address filter")
	limit := fs.Int("limit", 20, "maximum number of valid candidates to return")
	format := fs.String("format", "table", "output format: table or json")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *phraseRaw == "" {
		fmt.Fprintln(os.Stderr, "error: -phrase is required")
		return 2
	}
	words, err := LoadWordlist(*wordlistPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading wordlist: %v\n", err)
		return 1
	}
	cfg := RecoveryConfig{
		Passphrase:    *passphrase,
		AccountCount:  uint32(*accounts),
		TargetAddress: *target,
		MaxResults:    *limit,
	}
	matches, err := RecoverPhrase(ParsePattern(*phraseRaw), words, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "recovery error: %v\n", err)
		return 1
	}
	switch *format {
	case "table":
		fmt.Print(FormatTable(matches))
	case "json":
		out, err := FormatJSON(matches)
		if err != nil {
			fmt.Fprintf(os.Stderr, "json format error: %v\n", err)
			return 1
		}
		fmt.Print(out)
	default:
		fmt.Fprintf(os.Stderr, "unsupported -format %q (use table or json)\n", *format)
		return 2
	}
	return 0
}

func main() {
	os.Exit(runCLI(os.Args[1:]))
}
