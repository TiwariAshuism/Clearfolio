package binance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider/httpclient"
)

type Provider struct {
	baseURL    string
	httpClient *http.Client
	retry      httpclient.RetryConfig
}

func New(baseURL string) *Provider {
	return &Provider{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 4 * time.Second,
		},
		retry: httpclient.DefaultRetryConfig(),
	}
}

func (p *Provider) Name() string { return "binance" }

type tickerResp struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
}

func (p *Provider) GetPrice(ctx context.Context, asset string) (provider.Price, error) {
	a := strings.ToUpper(strings.TrimSpace(asset))
	if a == "" {
		return provider.Price{}, fmt.Errorf("empty asset")
	}

	symbol := a + "USDT"
	u, err := url.Parse(p.baseURL + "/api/v3/ticker/price")
	if err != nil {
		return provider.Price{}, err
	}
	q := u.Query()
	q.Set("symbol", symbol)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return provider.Price{}, err
	}

	resp, err := httpclient.DoWithRetry(ctx, p.httpClient, req, p.retry)
	if err != nil {
		return provider.Price{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return provider.Price{}, fmt.Errorf("binance status %d", resp.StatusCode)
	}

	var tr tickerResp
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return provider.Price{}, err
	}
	price, err := strconv.ParseFloat(tr.Price, 64)
	if err != nil {
		return provider.Price{}, fmt.Errorf("parse price: %w", err)
	}
	if price <= 0 {
		return provider.Price{}, fmt.Errorf("invalid price")
	}

	return provider.Price{
		Asset:     a,
		Price:     price,
		Currency:  "USDT",
		Timestamp: time.Now().UTC(),
		Source:    p.Name(),
	}, nil
}

func (p *Provider) GetPrices(ctx context.Context, assets []string) (map[string]provider.Price, error) {
	symbols := make([]string, 0, len(assets))
	assetBySymbol := make(map[string]string, len(assets))
	for _, raw := range assets {
		a := strings.ToUpper(strings.TrimSpace(raw))
		if a == "" {
			continue
		}
		sym := a + "USDT"
		symbols = append(symbols, sym)
		assetBySymbol[sym] = a
	}
	if len(symbols) == 0 {
		return nil, fmt.Errorf("empty assets")
	}

	// Binance supports:
	//   /api/v3/ticker/price?symbols=["BTCUSDT","ETHUSDT"]
	b, err := json.Marshal(symbols)
	if err != nil {
		return nil, err
	}

	u, err := url.Parse(p.baseURL + "/api/v3/ticker/price")
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("symbols", string(b))
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := httpclient.DoWithRetry(ctx, p.httpClient, req, p.retry)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("binance status %d", resp.StatusCode)
	}

	var rows []tickerResp
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return nil, err
	}

	out := make(map[string]provider.Price, len(rows))
	now := time.Now().UTC()
	for _, r := range rows {
		a, ok := assetBySymbol[r.Symbol]
		if !ok {
			continue
		}
		price, err := strconv.ParseFloat(r.Price, 64)
		if err != nil || price <= 0 {
			continue
		}
		out[a] = provider.Price{
			Asset:     a,
			Price:     price,
			Currency:  "USDT",
			Timestamp: now,
			Source:    p.Name(),
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("binance returned no prices")
	}
	return out, nil
}

