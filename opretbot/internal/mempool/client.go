package mempool

import (
  "bytes"
  "context"
  "encoding/json"
  "fmt"
  "io"
  "net/http"
  "time"
)

type Client struct {
  Base string
  h    *http.Client
}

func New(base string) *Client {
  return &Client{Base: base, h: &http.Client{Timeout: 15 * time.Second}}
}

type FeesRecommended struct {
  FastestFee  int `json:"fastestFee"`
  HalfHourFee int `json:"halfHourFee"`
  HourFee     int `json:"hourFee"`
  EconomyFee  int `json:"economyFee"`
  MinimumFee  int `json:"minimumFee"`
}

func (c *Client) FeesRecommended(ctx context.Context) (*FeesRecommended, error) {
  req, _ := http.NewRequestWithContext(ctx, "GET", c.Base+"/v1/fees/recommended", nil)
  resp, err := c.h.Do(req); if err != nil { return nil, err }
  defer resp.Body.Close()
  var out FeesRecommended
  if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
  return &out, nil
}

type UTXO struct {
  Txid  string `json:"txid"`
  Vout  int    `json:"vout"`
  Value int64  `json:"value"`
}

func (c *Client) UTXOs(ctx context.Context, address string) ([]UTXO, error) {
  req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/address/%s/utxo", c.Base, address), nil)
  resp, err := c.h.Do(req); if err != nil { return nil, err }
  defer resp.Body.Close()
  var out []UTXO
  if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
  return out, nil
}

func (c *Client) Broadcast(ctx context.Context, rawHex string) (string, error) {
  req, _ := http.NewRequestWithContext(ctx, "POST", c.Base+"/tx", bytes.NewBufferString(rawHex))
  req.Header.Set("Content-Type", "text/plain")
  resp, err := c.h.Do(req); if err != nil { return "", err }
  defer resp.Body.Close()
  b, _ := io.ReadAll(resp.Body)
  if resp.StatusCode != 200 { return "", fmt.Errorf("broadcast %d: %s", resp.StatusCode, string(b)) }
  return string(bytes.TrimSpace(b)), nil
}

type TxStatus struct {
  Confirmed   bool  `json:"confirmed"`
  BlockHeight int64 `json:"block_height"`
  BlockTime   int64 `json:"block_time"`
}
type TxInfo struct {
  Txid   string   `json:"txid"`
  Status TxStatus `json:"status"`
}

func (c *Client) Tx(ctx context.Context, txid string) (*TxInfo, error) {
  req, _ := http.NewRequestWithContext(ctx, "GET", c.Base+"/tx/"+txid, nil)
  resp, err := c.h.Do(req); if err != nil { return nil, err }
  defer resp.Body.Close()
  var out TxInfo
  if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
  return &out, nil
}

