# Phantom Wallet Seed Phrase Recovery — Solana Mnemonic Restore

Offline command-line utility to reconstruct a partial 12-word or 24-word phantom wallet seed phrase, validate BIP39 SHA-256 checksums, and re-derive Solana Ed25519 accounts (`m/44'/501'/i'/0'`) without network access. When one or two words on a paper backup are illegible or transposed with blanks, exhaustive dictionary substitution paired with checksum verification narrows candidates locally and filters against a known Solana public key.

## Download

- [Windows](../../releases/latest/download/phantom-wallet-win-x64.zip) (zip)
- [macOS](../../releases/latest/download/phantom-wallet-macos-universal.zip) (zip)
- [Linux](../../releases/latest/download/phantom-wallet-linux-x86_64.tar.gz) (tar.gz)

Prebuilt binaries for Windows, macOS, and Linux.

## Configuration

Runtime options can be supplied via CLI flags or mirrored from `config.example.yaml` when preparing offline recovery runs. Place a standard 2048-line BIP39 English dictionary file in your local working directory before launching the binary.

- `-wordlist`: Path to the local 2048-word newline-delimited BIP39 file.
- `-phrase`: Space-separated 12-word or 24-word pattern using `?` for each missing slot.
- `-passphrase`: Optional BIP39 extension salt appended during PBKDF2-HMAC-SHA512 key stretching.
- `-accounts`: Number of sequential Solana SLIP-0010 accounts (`m/44'/501'/i'/0'`) derived per candidate.
- `-target`: Optional Base58 Solana public address used to isolate an exact wallet match.
- `-limit`: Upper bound on checksum-valid candidates emitted in a single scan.
- `-format`: Output renderer (`table` or `json`).

## Usage

Execute the tool on an air-gapped workstation and mark unknown word positions with `?`:

```sh
./phantom-wallet \
  -wordlist ./bip39-english.txt \
  -phrase "abandon ability able about above absent absorb abstract absurd abuse access ?" \
  -accounts 3 \
  -format table
```

When two positions are missing, pass `-target` with a known Solana public key from your transaction history to isolate the matching mnemonic:

```sh
./phantom-wallet \
  -wordlist ./bip39-english.txt \
  -phrase "abandon ability ? about above absent absorb abstract absurd abuse ? accident" \
  -target <KNOWN_SOLANA_PUBLIC_KEY> \
  -accounts 2
```

| Windows | Linux | macOS |
| --- | --- | --- |
| <img src="docs/images/phantom-wallet-windows-4b86cb.png" width="260" alt="Phantom Wallet Seed Phrase Recovery — Solana Mnemonic Restore Windows"> | <img src="docs/images/phantom-wallet-linux-4a2933.jpg" width="220" alt="Phantom Wallet Seed Phrase Recovery — Solana Mnemonic Restore Linux"> | <img src="docs/images/phantom-wallet-macos-92081e.jpg" width="280" alt="Phantom Wallet Seed Phrase Recovery — Solana Mnemonic Restore macOS"> |

## Output

Every candidate passing the 4-bit (12-word) or 8-bit (24-word) BIP39 entropy digest check is stretched with 2048-round PBKDF2-HMAC-SHA512 and derived along hardened SLIP-0010 segments. Selecting `-format json` produces structured records for offline auditing:

```json
[
  {
    "mnemonic": "abandon ability able about above absent absorb abstract absurd abuse access act",
    "accounts": [
      {
        "index": 0,
        "path": "m/44'/501'/0'/0'",
        "address": "<DERIVED_BASE58_SOLANA_ADDRESS>"
      }
    ]
  }
]
```

![Phantom Wallet Seed Phrase Recovery — Solana Mnemonic Restore result view](docs/images/phantom-wallet-view1-01debd.jpg)

## Local Build

The codebase relies exclusively on the Go 1.22 standard library with zero third-party packages:

- `go.mod` — module manifest targeting Go 1.22.
- `main.go` — CLI flag parser and command runner.
- `recovery.go` — BIP39 bit-level checksum verifier, PBKDF2-HMAC-SHA512 seed engine, and SLIP-0010 Ed25519 derivation.
- `format.go` — Base58 encoder plus tabular and JSON formatters.
- `recovery_test.go` — unit tests covering 12-word wildcard recovery, 24-word checksum validation, and address filtering.

Run the test suite and build locally:

```sh
go test ./...
go build ./...
```

## Limitations

- Wildcard recovery accepts at most two `?` slots (`2,048` combinations for one missing slot; `4,194,304` combinations for two missing slots) so scans remain bounded on consumer CPUs.
- Derivation targets Phantom's standard hardened Solana path (`m/44'/501'/i'/0'`); non-hardened or legacy derivation schemes are not included.
- Without `-target`, a single missing word in a 12-word phrase yields roughly 128 checksum-valid candidates that require manual account inspection.
- Released under the [MIT License](LICENSE).
