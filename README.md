# Blockchain Transaction Monitor CLI

Terminal-based CLI tool that monitors Ethereum and Cronos wallet addresses in real time with a colored TUI.

## Build

```bash
make build
```

## Usage

```bash
# Watch a single address on Cronos
./bin/txmonitor watch 0xYourAddress --network cronos

# Watch multiple addresses on Ethereum
./bin/txmonitor watch 0xAddr1 0xAddr2 --network ethereum

# Fetch recent transaction history
./bin/txmonitor history 0xYourAddress --blocks 20 --network cronos

# Export transactions to JSON or CSV
./bin/txmonitor export 0xYourAddress txs.json --blocks 50 --network cronos

# Enable desktop notifications
./bin/txmonitor watch 0xYourAddress --notify
```

## Config

Create `~/.txmonitor.yaml`:

```yaml
network: cronos
addresses:
  - "0xYourWalletAddress"
infura_key: "your_key"
```

## Networks

| Network   | Endpoint                  |
|-----------|---------------------------|
| cronos    | `wss://ws.cronos.org`     |
| ethereum  | Requires Infura key       |
| goerli    | Requires Infura key       |
| localhost | `ws://127.0.0.1:8545`     |
