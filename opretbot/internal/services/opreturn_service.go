package services

import (
  "context"
  "database/sql"
  "encoding/hex"
  "fmt"
  "strings"
  "time"

  "github.com/google/uuid"

  "github.com/yourorg/opretbot/internal/config"
  "github.com/yourorg/opretbot/internal/mempool"
  "github.com/yourorg/opretbot/internal/models"
  "github.com/yourorg/opretbot/internal/opreturn"
)

type Store interface {
  Exec(query string, args ...any) (sql.Result, error)
  Query(query string, args ...any) (*sql.Rows, error)
}

type OpReturnService struct {
  db  Store
  cfg *config.Config
  mp  *mempool.Client
}

func NewOpReturnService(db Store, cfg *config.Config) *OpReturnService {
  base := cfg.MempoolBase
  return &OpReturnService{db: db, cfg: cfg, mp: mempool.New(base)}
}

// QUOTE
type Quote struct {
  Feerate int
  VBytes  int
  FeeSat  int64
  Tiers   *mempool.FeesRecommended
}

func (s *OpReturnService) Quote(ctx context.Context, msg []byte) (*Quote, error) {
  tiers, err := s.mp.FeesRecommended(ctx)
  if err != nil { return nil, err }
  vb := 58 + 31 + (2 + len(msg))
  fr := tiers.HalfHourFee
  fee := int64(fr) * int64(vb)
  fee += fee * int64(s.cfg.FeeSafetyPct) / 100
  return &Quote{Feerate: fr, VBytes: vb, FeeSat: fee, Tiers: tiers}, nil
}

// CREATE row
func (s *OpReturnService) Create(ctx context.Context, tgUser int64, cmd string, payload []byte, feeTier string, feerate int, vbytes int, feeQuote int64, total int64, bolt11, payhash string) (int64, string, error) {
  job := uuid.NewString()
  hexp := hex.EncodeToString(payload)
  res, err := s.db.Exec(`INSERT INTO opreturns
    (tg_user_id, command_text, payload_hex, fee_tier, feerate_sat_vb, vbytes_est, fee_quote_sat, service_fee_sat, total_sat, bolt11, payment_hash, status, job_id)
    VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
    tgUser, cmd, hexp, feeTier, feerate, vbytes, feeQuote, s.cfg.ServiceFeeSat, total, bolt11, payhash, models.StatusPending, job)
  if err != nil { return 0, "", err }
  id, _ := res.LastInsertId()
  return id, job, nil
}

// STATUS transitions
func (s *OpReturnService) MarkPaid(id int64) error {
  _, err := s.db.Exec(`UPDATE opreturns SET status='PAID', updated_at=CURRENT_TIMESTAMP WHERE id=?`, id)
  return err
}
func (s *OpReturnService) MarkBroadcasting(id int64) (bool, error) {
  res, err := s.db.Exec(`UPDATE opreturns SET status='BROADCASTING', updated_at=CURRENT_TIMESTAMP WHERE id=? AND status='PAID'`, id)
  if err != nil { return false, err }
  n, _ := res.RowsAffected()
  return n == 1, nil
}
func (s *OpReturnService) MarkBroadcast(id int64, txid string, fee int64, vbytes int) error {
  _, err := s.db.Exec(`UPDATE opreturns SET status='BROADCAST', txid=?, fee_quote_sat=?, vbytes_est=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, txid, fee, vbytes, id)
  return err
}
func (s *OpReturnService) MarkConfirmed(id int64, confs int) error {
  _, err := s.db.Exec(`UPDATE opreturns SET status='CONFIRMED', confirmations=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, confs, id)
  return err
}
func (s *OpReturnService) MarkFailed(id int64, e string) error {
  _, err := s.db.Exec(`UPDATE opreturns SET status='FAILED', error=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, e, id)
  return err
}
func (s *OpReturnService) SetBuiltTx(id int64, rawHex, txid, inTxid string, inVout int, inValue int64) error {
  _, err := s.db.Exec(`UPDATE opreturns SET raw_hex=?, txid=?, in_txid=?, in_vout=?, in_value_sat=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
    rawHex, txid, inTxid, inVout, inValue, id)
  return err
}

// BUILD / BROADCAST
func (s *OpReturnService) Build(ctx context.Context, payload []byte, feerate int) (*opreturn.BuildResult, error) {
  return opreturn.BuildSignedTx(ctx, opreturn.BuildParams{
    Network: s.cfg.Network, WIF: s.cfg.WIF, Message: payload, FeeRateSatVB: feerate, Client: s.mp,
  })
}
func (s *OpReturnService) BroadcastRaw(ctx context.Context, raw string) (string, error) {
  return s.mp.Broadcast(ctx, raw)
}

// Query exposes read-only access for admin/status handlers.
func (s *OpReturnService) Query(query string, args ...any) (*sql.Rows, error) {
  return s.db.Query(query, args...)
}

// BUMP FEE (RBF)
func (s *OpReturnService) BeginBump(id int64, newFeerate int) (bool, error) {
  res, err := s.db.Exec(`UPDATE opreturns SET status='BROADCASTING', prev_txid=txid, feerate_sat_vb=?, rbf_count=rbf_count+1, updated_at=CURRENT_TIMESTAMP WHERE id=? AND status='BROADCAST'`, newFeerate, id)
  if err != nil { return false, err }
  n, _ := res.RowsAffected()
  return n == 1, nil
}
func (s *OpReturnService) BumpFee(ctx context.Context, row models.OpReturn, newFeerate int) (string, error) {
  if row.Status != models.StatusBroadcast {
    return "", fmt.Errorf("job #%d not in BROADCAST", row.ID)
  }
  if newFeerate <= row.FeerateSatVB {
    return "", fmt.Errorf("new feerate (%d) must be higher than current feerate (%d)", newFeerate, row.FeerateSatVB)
  }
  locked, err := s.BeginBump(row.ID, newFeerate)
  if err != nil || !locked { return "", fmt.Errorf("unable to lock job #%d for RBF", row.ID) }

  payload, _ := hex.DecodeString(row.PayloadHex)
  br, err := opreturn.BuildSignedTx(ctx, opreturn.BuildParams{
    Network: s.cfg.Network, WIF: s.cfg.WIF, Message: payload,
    FeeRateSatVB: newFeerate, Client: s.mp,
    ForcedInput: &mempool.UTXO{Txid: row.InTxid, Vout: row.InVout, Value: row.InValueSat},
  })
  if err != nil { _ = s.MarkFailed(row.ID, "rbf build: "+err.Error()); return "", err }

  if err := s.SetBuiltTx(row.ID, br.RawHex, br.TxID, br.InTxid, br.InVout, br.InValueSat); err != nil {
    _ = s.MarkFailed(row.ID, "rbf persist: "+err.Error()); return "", err
  }

  txid, err := s.mp.Broadcast(ctx, br.RawHex)
  if err != nil {
    _ = s.MarkFailed(row.ID, "rbf broadcast: "+err.Error())
    return "", err
  }

  _ = s.MarkBroadcast(row.ID, txid, br.FeeSat, br.VBytes)
  return txid, nil
}

// REAPER + CONFIRM WATCHER
func (s *OpReturnService) ReaperStart(ctx context.Context) {
  go s.resumePaidOrBroadcasting(ctx)
  go s.confirmWatcher(ctx)
}

func (s *OpReturnService) resumePaidOrBroadcasting(ctx context.Context) {
  tick := time.NewTicker(time.Duration(s.cfg.BroadcastRetrySeconds) * time.Second)
  for {
    select { case <-ctx.Done(): return; case <-tick.C: }
    rows, _ := s.db.Query(`SELECT id, payload_hex, feerate_sat_vb, txid, raw_hex, status, in_txid, in_vout, in_value_sat, rbf_count, prev_txid, fee_quote_sat, vbytes_est FROM opreturns WHERE status IN ('PAID','BROADCASTING')`)
    for rows.Next() {
      var r models.OpReturn
      _ = rows.Scan(&r.ID, &r.PayloadHex, &r.FeerateSatVB, &r.TxID, &r.RawHex, &r.Status, &r.InTxid, &r.InVout, &r.InValueSat, &r.RBFCount, &r.PrevTxID, &r.FeeQuoteSat, &r.VBytesEst)
      payload, _ := hex.DecodeString(r.PayloadHex)

      if r.Status == models.StatusPaid {
        locked, err := s.MarkBroadcasting(r.ID)
        if err != nil || !locked { continue }
      }

      isBump := (r.Status == models.StatusBroadcasting) && (r.RBFCount > 0 || r.PrevTxID != "")
      if r.RawHex == "" || isBump {
        var br *opreturn.BuildResult
        var err error
        if isBump {
          br, err = opreturn.BuildSignedTx(ctx, opreturn.BuildParams{
            Network: s.cfg.Network, WIF: s.cfg.WIF, Message: payload,
            FeeRateSatVB: r.FeerateSatVB, Client: s.mp,
            ForcedInput: &mempool.UTXO{Txid: r.InTxid, Vout: r.InVout, Value: r.InValueSat},
          })
        } else {
          br, err = s.Build(ctx, payload, r.FeerateSatVB)
        }
        if err != nil { _ = s.MarkFailed(r.ID, "build: "+err.Error()); continue }
        _ = s.SetBuiltTx(r.ID, br.RawHex, br.TxID, br.InTxid, br.InVout, br.InValueSat)
        r.RawHex, r.TxID = br.RawHex, br.TxID
      }

      if info, err := s.mp.Tx(ctx, r.TxID); err == nil && info.Txid != "" {
        if info.Status.Confirmed { _ = s.MarkConfirmed(r.ID, s.cfg.MinConfirmations) } else { _ = s.MarkBroadcast(r.ID, r.TxID, r.FeeQuoteSat, r.VBytesEst) }
        continue
      }

      txid, err := s.mp.Broadcast(ctx, r.RawHex)
      if err != nil {
        if strings.Contains(err.Error(), "already in mempool") || strings.Contains(err.Error(), "already known") || strings.Contains(err.Error(), "already in block chain") {
          _ = s.MarkBroadcast(r.ID, r.TxID, r.FeeQuoteSat, r.VBytesEst)
          continue
        }
        _ = s.MarkFailed(r.ID, "broadcast: "+err.Error())
        continue
      }
      _ = s.MarkBroadcast(r.ID, txid, r.FeeQuoteSat, r.VBytesEst)
    }
    rows.Close()
  }
}

func (s *OpReturnService) confirmWatcher(ctx context.Context) {
  tick := time.NewTicker(time.Duration(s.cfg.ConfirmPollSeconds) * time.Second)
  for {
    select { case <-ctx.Done(): return; case <-tick.C: }
    rows, _ := s.db.Query(`SELECT id, txid FROM opreturns WHERE status='BROADCAST' AND txid<>''`)
    for rows.Next() {
      var id int64; var tx string
      _ = rows.Scan(&id, &tx)
      info, err := s.mp.Tx(ctx, tx)
      if err != nil { continue }
      if info.Status.Confirmed { _ = s.MarkConfirmed(id, s.cfg.MinConfirmations) }
    }
    rows.Close()
  }
}

