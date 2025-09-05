package config

import (
  "os"
  "strconv"
)

type Config struct {
  // Telegram
  TelegramBotToken string
  AdminUserID      int64

  // Lightning (Phoenixd HTTP)
  PhoenixdURL      string
  PhoenixdPassword string

  // DB
  DatabasePath     string

  // Network / mempool
  Network          string // "mainnet" | "testnet"
  MempoolBase      string // e.g. https://mempool.space/api  or .../testnet/api

  // Fees / limits
  ServiceFeeSat    int64
  FeeSafetyPct     int
  MaxOPRBytes      int

  // Secrets
  WIF              string // MUST come from env var, no default

  // Timers
  PaymentTimeoutSeconds  int
  BroadcastRetrySeconds  int
  ConfirmPollSeconds     int
  MinConfirmations       int
}

func getenv(k, def string) string {
  if v := os.Getenv(k); v != "" { return v }
  return def
}
func geti(k string, def int) int {
  v := getenv(k, ""); if v == "" { return def }
  n, _ := strconv.Atoi(v); return n
}
func geti64(k string, def int64) int64 {
  v := getenv(k, ""); if v == "" { return def }
  n, _ := strconv.ParseInt(v, 10, 64); return n
}

func Load() *Config {
  c := &Config{
    TelegramBotToken: getenv("TELEGRAM_BOT_TOKEN", ""),
    AdminUserID:      int64(geti("ADMIN_USER_ID", 0)),
    PhoenixdURL:      getenv("PHOENIXD_URL", "http://127.0.0.1:9740"),
    PhoenixdPassword: getenv("PHOENIXD_PASSWORD", ""),

    DatabasePath:     getenv("DATABASE_PATH", "./opretbot.db"),

    Network:          getenv("NETWORK", "mainnet"),
    MempoolBase:      getenv("MEMPOOL_BASE", "https://mempool.space/api"),

    ServiceFeeSat:    geti64("SERVICE_FEE_SAT", 1000),
    FeeSafetyPct:     geti("FEE_SAFETY_PCT", 10),
    MaxOPRBytes:      geti("MAX_OPRETURN_BYTES", 80),

    WIF:              os.Getenv("WIF"),

    PaymentTimeoutSeconds: geti("PAYMENT_TIMEOUT_SECONDS", 600),
    BroadcastRetrySeconds: geti("BROADCAST_RETRY_SECONDS", 10),
    ConfirmPollSeconds:    geti("CONFIRM_POLL_SECONDS", 30),
    MinConfirmations:      geti("MIN_CONFIRMATIONS", 1),
  }
  return c
}

