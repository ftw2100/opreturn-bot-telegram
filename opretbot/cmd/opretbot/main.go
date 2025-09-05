package main

import (
  "context"
  "log"
  "os"
  "path/filepath"
  "strings"

  "github.com/yourorg/opretbot/internal/config"
  "github.com/yourorg/opretbot/internal/database"
  "github.com/yourorg/opretbot/internal/lightning"
  "github.com/yourorg/opretbot/internal/services"
  "github.com/yourorg/opretbot/internal/telegram"
)

func applyMigrations(db *database.DB, dir string) error {
  files := []string{"001_init.sql", "002_indexes.sql", "003_add_columns.sql", "004_rbf_fields.sql"}
  for _, f := range files {
    path := filepath.Join(dir, f)
    b, err := os.ReadFile(path)
    if err != nil { return err }
    stmts := strings.Split(string(b), ";")
    for _, s := range stmts {
      ss := strings.TrimSpace(s)
      if ss == "" { continue }
      if _, err := db.Exec(ss); err != nil { return err }
    }
  }
  return nil
}

func main() {
  cfg := config.Load()
  if cfg.WIF == "" { log.Fatal("WIF env is required") }

  db, err := database.Open(cfg.DatabasePath)
  if err != nil { log.Fatal(err) }
  defer db.Close()
  if err := applyMigrations(db, filepath.Join("internal", "database", "migrations")); err != nil { log.Fatal(err) }

  ln := lightning.NewPhoenixd(cfg.PhoenixdURL, cfg.PhoenixdPassword)
  svc := services.NewOpReturnService(db, cfg)
  ctx, cancel := context.WithCancel(context.Background())
  defer cancel()
  svc.ReaperStart(ctx)

  bot, err := telegram.New(cfg.TelegramBotToken, cfg, ln, svc)
  if err != nil { log.Fatal(err) }
  if err := bot.Start(); err != nil { log.Fatal(err) }
}

