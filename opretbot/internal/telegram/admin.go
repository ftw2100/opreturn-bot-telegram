package telegram

import (
  "context"
  "database/sql"
  "fmt"
  "strconv"
  "strings"

  tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

  "github.com/yourorg/opretbot/internal/models"
)

type rowFetcher interface {
  Query(query string, args ...any) (*sql.Rows, error)
}

func (b *Bot) handleBumpFee(m *tgbotapi.Message) {
  if m.From.ID != b.cfg.AdminUserID { return }
  parts := strings.Fields(m.Text)
  if len(parts) != 3 { b.send(m.Chat.ID, "Usage: /bump_fee {ref_id} {new_feerate_sat_vB}"); return }
  id, err1 := strconv.ParseInt(parts[1], 10, 64)
  newFR, err2 := strconv.Atoi(parts[2])
  if err1 != nil || err2 != nil || newFR <= 0 { b.send(m.Chat.ID, "Invalid arguments."); return }

  rows, _ := b.svc.Query(`SELECT id, payload_hex, feerate_sat_vb, status, in_txid, in_vout, in_value_sat, txid FROM opreturns WHERE id=?`, id)
  if !rows.Next() { b.send(m.Chat.ID, "Not found"); return }
  var r models.OpReturn
  _ = rows.Scan(&r.ID, &r.PayloadHex, &r.FeerateSatVB, &r.Status, &r.InTxid, &r.InVout, &r.InValueSat, &r.TxID)
  rows.Close()

  txid, err := b.svc.BumpFee(context.Background(), r, newFR)
  if err != nil { b.send(m.Chat.ID, fmt.Sprintf("❌ RBF failed: %v", err)); return }
  b.send(m.Chat.ID, fmt.Sprintf("✅ RBF ok. New txid: %s", txid))
}

func (b *Bot) handleRetry(m *tgbotapi.Message) { /* optional admin retry */ }
func (b *Bot) handleStatus(m *tgbotapi.Message) { /* show row */ }

