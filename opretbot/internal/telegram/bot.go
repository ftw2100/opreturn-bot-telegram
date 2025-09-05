package telegram

import (
  "context"
  "crypto/sha256"
  "encoding/hex"
  "fmt"
  "strings"
  "time"

  tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
  "github.com/skip2/go-qrcode"

  "github.com/yourorg/opretbot/internal/config"
  "github.com/yourorg/opretbot/internal/lightning"
  "github.com/yourorg/opretbot/internal/services"
)

type Bot struct {
  tg   *tgbotapi.BotAPI
  cfg  *config.Config
  ln   lightning.Provider
  svc  *services.OpReturnService
}

func New(token string, cfg *config.Config, ln lightning.Provider, svc *services.OpReturnService) (*Bot, error) {
  tg, err := tgbotapi.NewBotAPI(token); if err != nil { return nil, err }
  return &Bot{tg: tg, cfg: cfg, ln: ln, svc: svc}, nil
}

func (b *Bot) Start() error {
  u := tgbotapi.NewUpdate(0)
  u.Timeout = 30
  updates := b.tg.GetUpdatesChan(u)
  for up := range updates {
    if up.Message == nil { continue }
    if strings.HasPrefix(up.Message.Text, "/opreturn") { b.handleOpReturn(up.Message); continue }
    if strings.HasPrefix(up.Message.Text, "/bump_fee") { b.handleBumpFee(up.Message); continue }
    if strings.HasPrefix(up.Message.Text, "/retry_opreturn") { b.handleRetry(up.Message); continue }
    if strings.HasPrefix(up.Message.Text, "/status_opreturn") { b.handleStatus(up.Message); continue }
  }
  return nil
}

func (b *Bot) send(chatID int64, text string) {
  msg := tgbotapi.NewMessage(chatID, text)
  msg.ParseMode = "Markdown"
  _, _ = b.tg.Send(msg)
}

func smartUnquote(s string) string {
  s = strings.TrimSpace(s)
  if (strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"")) || (strings.HasPrefix(s, "'") && strings.HasSuffix(s, "'")) {
    return s[1:len(s)-1]
  }
  return s
}

func (b *Bot) handleOpReturn(m *tgbotapi.Message) {
  chatID := m.Chat.ID
  raw := strings.TrimSpace(strings.TrimPrefix(m.Text, "/opreturn"))
  if raw == "" { b.send(chatID, "Usage: /opreturn {message}"); return }
  payload := []byte(smartUnquote(raw))
  if len(payload) > b.cfg.MaxOPRBytes {
    b.send(chatID, fmt.Sprintf("Message too large (%d>%d bytes)", len(payload), b.cfg.MaxOPRBytes))
    return
  }

  q, err := b.svc.Quote(context.Background(), payload)
  if err != nil { b.send(chatID, "Fee quote error"); return }
  total := b.cfg.ServiceFeeSat + q.FeeSat
  desc := "opreturn:" + hex.EncodeToString(sha256.New().Sum(payload))

  inv, err := b.ln.CreateInvoice(context.Background(), total, desc)
  if err != nil { b.send(chatID, "LN invoice creation failed"); return }

  id, job, err := b.svc.Create(context.Background(), m.From.ID, m.Text, payload, "halfHour", q.Feerate, q.VBytes, q.FeeSat, total, inv.PaymentRequest, inv.PaymentHash)
  if err != nil { b.send(chatID, "DB error"); return }

  tiers := struct{Fast,Half,Hour,Economy int}{q.Tiers.FastestFee, q.Tiers.HalfHourFee, q.Tiers.HourFee, q.Tiers.EconomyFee}
  preview := string(payload)
  if len(preview) > 32 { preview = preview[:32]+"…" }
  b.send(chatID, fmt.Sprintf("%s\n\nRef: #%d (%s)", FormatQuote(preview, tiers, total, b.cfg.ServiceFeeSat, q.FeeSat, q.Feerate, q.VBytes), id, job))

  // QR code image of bolt11 (optional)
  if png, err := qrcode.Encode(inv.PaymentRequest, qrcode.Low, 256); err == nil {
    file := tgbotapi.FileBytes{Name: "invoice.png", Bytes: png}
    photo := tgbotapi.NewPhoto(chatID, file)
    photo.Caption = "Scan to pay ⚡"
    _, _ = b.tg.Send(photo)
  }

  go b.monitorOpReturn(chatID, id, inv.PaymentHash, payload, q.Feerate, time.Duration(b.cfg.PaymentTimeoutSeconds)*time.Second)
}

func (b *Bot) monitorOpReturn(chatID, rowID int64, payhash string, payload []byte, feerate int, timeout time.Duration) {
  deadline := time.Now().Add(timeout)
  for time.Now().Before(deadline) {
    paid, _ := b.ln.CheckPayment(context.Background(), payhash)
    if paid {
      _ = b.svc.MarkPaid(rowID)
      locked, _ := b.svc.MarkBroadcasting(rowID)
      if !locked { b.send(chatID, fmt.Sprintf("✅ Payment received (ref #%d). Broadcasting queued.", rowID)); return }

      br, err := b.svc.Build(context.Background(), payload, feerate)
      if err != nil { _ = b.svc.MarkFailed(rowID, err.Error()); b.send(chatID, fmt.Sprintf("❌ Build error (ref #%d)", rowID)); return }
      _ = b.svc.SetBuiltTx(rowID, br.RawHex, br.TxID, br.InTxid, br.InVout, br.InValueSat)

      txid, err := b.svc.BroadcastRaw(context.Background(), br.RawHex)
      if err != nil { _ = b.svc.MarkFailed(rowID, "broadcast: "+err.Error()); b.send(chatID, fmt.Sprintf("❌ Broadcast error (ref #%d)", rowID)); return }
      _ = b.svc.MarkBroadcast(rowID, txid, br.FeeSat, br.VBytes)

      base := "https://mempool.space/tx/"
      if b.cfg.Network == "testnet" { base = "https://mempool.space/testnet/tx/" }
      b.send(chatID, fmt.Sprintf("✅ Broadcasted! Txid: %s\nView: %s%s", txid, base, txid))
      return
    }
    time.Sleep(5 * time.Second)
  }
  b.send(chatID, fmt.Sprintf("⏰ Payment timeout (ref #%d).", rowID))
}

