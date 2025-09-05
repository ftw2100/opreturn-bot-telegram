CREATE TABLE IF NOT EXISTS opreturns (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  tg_user_id INTEGER NOT NULL,
  command_text TEXT NOT NULL,
  payload_hex TEXT NOT NULL,

  fee_tier TEXT NOT NULL,
  feerate_sat_vb INTEGER NOT NULL,
  vbytes_est INTEGER NOT NULL,
  fee_quote_sat INTEGER NOT NULL,
  service_fee_sat INTEGER NOT NULL,
  total_sat INTEGER NOT NULL,

  bolt11 TEXT NOT NULL,
  payment_hash TEXT NOT NULL,

  status TEXT NOT NULL,
  txid TEXT DEFAULT '',
  raw_hex TEXT DEFAULT '',
  error TEXT DEFAULT '',

  confirmations INTEGER DEFAULT 0,
  job_id TEXT DEFAULT '',

  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

