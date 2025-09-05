package lightning

import (
  "bytes"
  "context"
  "encoding/json"
  "fmt"
  "net/http"
  "time"
)

type Phoenixd struct {
  base string
  pass string
  h    *http.Client
}

func NewPhoenixd(base, pass string) *Phoenixd {
  return &Phoenixd{base: base, pass: pass, h: &http.Client{Timeout: 10 * time.Second}}
}

func (p *Phoenixd) CreateInvoice(ctx context.Context, sats int64, memo string) (*Invoice, error) {
  // Implement against your phoenixd endpoints; shape below is indicative.
  body := map[string]any{"amountSat": sats, "description": memo}
  b, _ := json.Marshal(body)
  req, _ := http.NewRequestWithContext(ctx, "POST", p.base+"/createinvoice", bytes.NewReader(b))
  req.Header.Set("Authorization", "Basic "+p.pass)
  req.Header.Set("Content-Type", "application/json")
  resp, err := p.h.Do(req); if err != nil { return nil, err }
  defer resp.Body.Close()
  if resp.StatusCode != 200 { return nil, fmt.Errorf("phoenixd %d", resp.StatusCode) }
  var out struct {
    PaymentRequest string `json:"bolt11"`
    PaymentHash    string `json:"paymentHash"`
    AmountSat      int64  `json:"amountSat"`
    ExpiresAtUnix  int64  `json:"expiresAt"`
  }
  if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
  inv := Invoice(out)
  return &inv, nil
}

func (p *Phoenixd) CheckPayment(ctx context.Context, ph string) (bool, error) {
  req, _ := http.NewRequestWithContext(ctx, "GET", p.base+"/invoice/"+ph, nil)
  req.Header.Set("Authorization", "Basic "+p.pass)
  resp, err := p.h.Do(req); if err != nil { return false, err }
  defer resp.Body.Close()
  if resp.StatusCode != 200 { return false, fmt.Errorf("phoenixd %d", resp.StatusCode) }
  var out struct{ Paid bool `json:"paid"` }
  if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return false, err }
  return out.Paid, nil
}

