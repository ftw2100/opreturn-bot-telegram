SHELL := /usr/bin/bash

APP := opretbot
BIN := bin/$(APP)

.PHONY: all build test run tidy clean

all: build

build:
	go build -o $(BIN) ./cmd/opretbot

test:
	go test ./...

run: build
	NETWORK?=mainnet
	MEMPOOL_BASE?=https://mempool.space/api
	TELEGRAM_BOT_TOKEN?=
	PHOENIXD_URL?=http://127.0.0.1:9740
	PHOENIXD_PASSWORD?=
	WIF?=
	DATABASE_PATH?=./opretbot.db
	WIF=$$WIF TELEGRAM_BOT_TOKEN=$$TELEGRAM_BOT_TOKEN PHOENIXD_URL=$$PHOENIXD_URL PHOENIXD_PASSWORD=$$PHOENIXD_PASSWORD NETWORK=$$NETWORK MEMPOOL_BASE=$$MEMPOOL_BASE DATABASE_PATH=$$DATABASE_PATH $(BIN)

tidy:
	go mod tidy

clean:
	rm -rf bin

