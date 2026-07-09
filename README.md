# Phantom Wallet Seed Phrase Recovery — Solana Mnemonic Restore

Offline command-line utility to reconstruct a partial 12-word or 24-word phantom wallet seed phrase, validate BIP39 SHA-256 checksums, and re-derive Solana Ed25519 accounts (`m/44'/501'/i'/0'`) without network access. When one or two words on a paper backup are illegible or transposed with blanks, exhaustive dictionary substitution paired with checksum verification narrows candidates locally and filters against a known Solana public key.

## Download

- [Windows](../../releases/latest/download/phantom-wallet-win-x64.zip) (zip)
- [macOS](../../releases/latest/download/phantom-wallet-macos-universal.zip) (zip)
- [Linux](../../releases/latest/download/phantom-wallet-linux-x86_64.tar.gz) (tar.gz)

Prebuilt binaries for Windows, macOS, and Linux.

## Configuration

Runtime options can be supplied via CLI flags or mirrored from `config.example.yaml` when preparing offline recovery runs. Place a standard 2048-line BIP39 English dictionary file in your local working directory before launching the binary.

