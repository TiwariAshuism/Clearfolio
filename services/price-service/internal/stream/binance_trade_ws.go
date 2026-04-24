package stream

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type PriceUpdater interface {
	UpsertTradePriceUSDT(ctx context.Context, asset string, price float64, ts time.Time, source string) error
}

type BinanceTradeStream struct {
	wsURL   string
	log     *slog.Logger
	updater PriceUpdater
}

func NewBinanceTradeStream(wsURL string, log *slog.Logger, updater PriceUpdater) *BinanceTradeStream {
	if log == nil {
		log = slog.Default()
	}
	return &BinanceTradeStream{
		wsURL:   strings.TrimSpace(wsURL),
		log:     log,
		updater: updater,
	}
}

type tradeMsg struct {
	EventTime int64  `json:"E"`
	Symbol    string `json:"s"`
	Price     string `json:"p"`
}

func (b *BinanceTradeStream) Run(ctx context.Context) error {
	if b.wsURL == "" {
		return errors.New("missing ws url")
	}
	if b.updater == nil {
		return errors.New("missing updater")
	}
	if _, err := url.Parse(b.wsURL); err != nil {
		return fmt.Errorf("invalid ws url: %w", err)
	}

	backoff := time.Second
	for {
		if err := b.runOnce(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			b.log.Warn("binance ws failed; retrying", "err", err, "backoff", backoff.String())
			t := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				t.Stop()
				return ctx.Err()
			case <-t.C:
			}
			if backoff < 30*time.Second {
				backoff *= 2
			}
			continue
		}
		backoff = time.Second
	}
}

func (b *BinanceTradeStream) runOnce(ctx context.Context) error {
	dialer := websocket.Dialer{
		HandshakeTimeout: 5 * time.Second,
	}

	conn, _, err := dialer.DialContext(ctx, b.wsURL, nil)
	if err != nil {
		return err
	}
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			_ = conn.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(5*time.Second))
		default:
			_, data, err := conn.ReadMessage()
			if err != nil {
				return err
			}

			var msg tradeMsg
			if err := json.Unmarshal(data, &msg); err != nil {
				continue
			}
			if msg.Symbol == "" || msg.Price == "" {
				continue
			}

			price, err := parseFloat(msg.Price)
			if err != nil || price <= 0 {
				continue
			}

			asset := strings.TrimSuffix(strings.ToUpper(msg.Symbol), "USDT")
			if asset == "" {
				continue
			}
			ts := time.UnixMilli(msg.EventTime).UTC()
			if ts.IsZero() {
				ts = time.Now().UTC()
			}

			if err := b.updater.UpsertTradePriceUSDT(ctx, asset, price, ts, "binance_ws"); err != nil {
				b.log.Debug("binance ws upsert failed", "asset", asset, "err", err)
			}
		}
	}
}

func parseFloat(s string) (float64, error) {
	// Binance sends decimals as strings.
	var f float64
	_, err := fmt.Sscanf(strings.TrimSpace(s), "%f", &f)
	return f, err
}

