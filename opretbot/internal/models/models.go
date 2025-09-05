package models

import "time"

const (
  StatusPending      = "PENDING"
  StatusPaid         = "PAID"
  StatusBroadcasting = "BROADCASTING"
  StatusBroadcast    = "BROADCAST"
  StatusConfirmed    = "CONFIRMED"
  StatusFailed       = "FAILED"
)

type OpReturn struct {
  ID            int64
  TgUserID      int64
  CommandText   string
  PayloadHex    string

  FeeTier       string
  FeerateSatVB  int
  VBytesEst     int
  FeeQuoteSat   int64
  ServiceFeeSat int64
  TotalSat      int64

  Bolt11        string
  PaymentHash   string

  Status        string
  TxID          string
  RawHex        string
  Error         string

  Confirmations int
  JobID         string

  InTxid        string
  InVout        int
  InValueSat    int64
  RBFCount      int
  PrevTxID      string

  CreatedAt     time.Time
  UpdatedAt     time.Time
}

