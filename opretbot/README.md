## opretbot

Telegram bot that sells OP_RETURN inscriptions paid via Lightning (phoenixd) and broadcasts RBF-enabled P2WPKH transactions.

### Quick start

1. Set env vars (see `.env.example`). Do NOT store `WIF` in `.env`.
2. Run:

```bash
make tidy
make test
make build
```

### Docker entrypoint

`docker/entrypoint.sh` can read `WIF_FILE` and export `WIF` at runtime.

