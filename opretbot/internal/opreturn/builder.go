package opreturn

import (
  "bytes"
  "context"
  "encoding/hex"
  "errors"
  "fmt"
  "math"
  "strings"

  "github.com/btcsuite/btcd/chaincfg"
  "github.com/btcsuite/btcd/chaincfg/chainhash"
  "github.com/btcsuite/btcd/txscript"
  "github.com/btcsuite/btcd/wire"
  "github.com/btcsuite/btcutil"

  mem "github.com/yourorg/opretbot/internal/mempool"
)

const P2WPKHDustThreshold = 330

type BuildParams struct {
  Network      string
  WIF          string
  Message      []byte
  FeeRateSatVB int
  Client       *mem.Client
  ForcedInput  *mem.UTXO
}

type BuildResult struct {
  RawHex      string
  VBytes      int
  FeeSat      int64
  InTxid      string
  InVout      int
  InValueSat  int64
  Change      int64
  FromAddress string
  TxID        string
}

func selectMinWaste(utxos []mem.UTXO, need int64) *mem.UTXO {
  var best *mem.UTXO
  bestWaste := int64(math.MaxInt64)
  for i := range utxos {
    u := utxos[i]
    if u.Value < need+P2WPKHDustThreshold { continue }
    w := u.Value - need
    if w < bestWaste { bestWaste = w; best = &u }
  }
  if best != nil { return best }
  var mx *mem.UTXO
  for i := range utxos {
    if mx == nil || utxos[i].Value > mx.Value { mx = &utxos[i] }
  }
  if mx != nil && mx.Value >= need+P2WPKHDustThreshold { return mx }
  return nil
}

func BuildSignedTx(ctx context.Context, p BuildParams) (*BuildResult, error) {
  if len(p.Message) == 0 { return nil, errors.New("empty message") }

  wifStr := p.WIF
  if strings.HasPrefix(wifStr, "p2wpkh:") { wifStr = strings.TrimPrefix(wifStr, "p2wpkh:") }
  wif, err := btcutil.DecodeWIF(wifStr); if err != nil { return nil, fmt.Errorf("wif: %w", err) }

  var net *chaincfg.Params
  switch p.Network {
  case "mainnet": net = &chaincfg.MainNetParams
  case "testnet": net = &chaincfg.TestNet3Params
  default: return nil, fmt.Errorf("unknown network %q", p.Network)
  }

  pub := wif.PrivKey.PubKey()
  pkHash := btcutil.Hash160(pub.SerializeCompressed())
  addr, err := btcutil.NewAddressWitnessPubKeyHash(pkHash, net); if err != nil { return nil, err }
  from := addr.EncodeAddress()

  var sel *mem.UTXO
  if p.ForcedInput != nil {
    sel = p.ForcedInput
  } else {
    uts, err := p.Client.UTXOs(ctx, from); if err != nil { return nil, err }
    vbEst := 58 + 31 + (2 + len(p.Message))
    need := int64(p.FeeRateSatVB) * int64(vbEst)
    sel = selectMinWaste(uts, need)
    if sel == nil { return nil, fmt.Errorf("insufficient utxo: need >= %d", need+P2WPKHDustThreshold) }
  }

  tx := wire.NewMsgTx(wire.TxVersion)
  h, _ := chainhash.NewHashFromStr(sel.Txid)

  // RBF opt-in: sequence < Max-1
  in := wire.NewTxIn(wire.NewOutPoint(h, uint32(sel.Vout)), nil, nil)
  in.Sequence = wire.MaxTxInSequenceNum - 2
  tx.AddTxIn(in)

  opret, err := txscript.NullDataScript(p.Message); if err != nil { return nil, err }
  tx.AddTxOut(wire.NewTxOut(0, opret))

  vbEst := 58 + 31 + (2 + len(p.Message))
  feeSat := int64(p.FeeRateSatVB) * int64(vbEst)

  change := sel.Value - feeSat
  if change > 0 && change < P2WPKHDustThreshold { feeSat += change; change = 0 }
  if change > 0 {
    cs, _ := txscript.PayToAddrScript(addr)
    tx.AddTxOut(wire.NewTxOut(change, cs))
  }

  pkScript, _ := txscript.PayToAddrScript(addr)
  prev := txscript.NewCannedPrevOutputFetcher(pkScript, sel.Value)
  sigh := txscript.NewTxSigHashes(tx, prev)
  sig, err := txscript.WitnessSignature(tx, sigh, 0, sel.Value, pkScript, txscript.SigHashAll, wif.PrivKey, true)
  if err != nil { return nil, err }
  tx.TxIn[0].Witness = sig

  var buf bytes.Buffer
  _ = tx.Serialize(&buf)
  raw := hex.EncodeToString(buf.Bytes())
  txid := tx.TxHash().String()

  return &BuildResult{
    RawHex: raw, VBytes: len(buf.Bytes()), FeeSat: feeSat,
    InTxid: sel.Txid, InVout: sel.Vout, InValueSat: sel.Value,
    Change: change, FromAddress: from, TxID: txid,
  }, nil
}

