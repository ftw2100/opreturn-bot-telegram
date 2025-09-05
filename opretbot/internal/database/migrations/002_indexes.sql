CREATE INDEX IF NOT EXISTS idx_opreturns_payment_hash ON opreturns(payment_hash);
CREATE INDEX IF NOT EXISTS idx_opreturns_status ON opreturns(status);
CREATE INDEX IF NOT EXISTS idx_opreturns_created_at ON opreturns(created_at);

