# Offline Quickstart

1. Transfer the release archive and a verified 2048-line `bip39-english.txt` wordlist file to an offline machine.
2. Extract the archive and verify that network interfaces are disabled before typing any recovery words.
3. Replace up to two unknown positions in your 12-word or 24-word mnemonic with `?`.
4. Run `./phantom-wallet -wordlist ./bip39-english.txt -phrase "<YOUR_PATTERN>" -accounts 3`.
5. Provide `-target <SOLANA_PUBLIC_KEY>` whenever you know at least one derived Solana address to filter checksum collisions immediately.
