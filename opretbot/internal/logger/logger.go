package logger

import (
  "os"
  "github.com/rs/zerolog"
  "github.com/rs/zerolog/log"
)

func Init() zerolog.Logger {
  zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
  l := log.Output(zerolog.NewConsoleWriter()).Level(zerolog.InfoLevel)
  _ = os.Setenv("TZ", "UTC")
  return l
}

