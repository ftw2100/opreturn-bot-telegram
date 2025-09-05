package telegram

import "fmt"

func FormatQuote(preview string, tiers struct{Fast,Half,Hour,Economy int}, total, service, fee int64, fr, vb int) string {
  return fmt.Sprintf(`⚡ Lightning Invoice Generated!

📝 Message to inscribe: %q
💰 Total Amount: %d sats
   ├─ Service fee: %d sats
   └─ Network fees: %d sats (%d sat/vB × %d vbytes)

💰 Current fees (sat/vB):
🚀 Fast: %d
⏰ 30min: %d
🕐 1h: %d
💡 Economic: %d`, preview, total, service, fee, fr, vb, tiers.Fast, tiers.Half, tiers.Hour, tiers.Economy)
}

