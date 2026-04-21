package coingecko

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider/httpclient"
)

type Provider struct {
	baseURL    string
	apiKey     string
	assetToID  map[string]string
	httpClient *http.Client
	retry      httpclient.RetryConfig
}

type Options struct {
	BaseURL          string
	APIKey           string
	AssetToIDOverride map[string]string
}

func New(opts Options) *Provider {
	m := defaultAssetToID()
	for k, v := range opts.AssetToIDOverride {
		kk := strings.ToUpper(strings.TrimSpace(k))
		vv := strings.TrimSpace(v)
		if kk == "" || vv == "" {
			continue
		}
		m[kk] = vv
	}

	return &Provider{
		baseURL:   strings.TrimRight(opts.BaseURL, "/"),
		apiKey:    strings.TrimSpace(opts.APIKey),
		assetToID: m,
		httpClient: &http.Client{
			Timeout: 6 * time.Second,
		},
		retry: httpclient.DefaultRetryConfig(),
	}
}

func (p *Provider) Name() string { return "coingecko" }

func defaultAssetToID() map[string]string {
	return map[string]string{
		"BTC":   "bitcoin",
		"ETH":   "ethereum",
		"SOL":   "solana",
		"BNB":   "binancecoin",
		"XRP":   "ripple",
		"ADA":   "cardano",
		"DOGE":  "dogecoin",
		"MATIC": "matic-network",
		"AVAX":  "avalanche-2",
		"LINK":  "chainlink",
		"USDT":  "tether",
		"USDC":  "usd-coin",
	}
}

func (p *Provider) GetPrice(ctx context.Context, asset string) (provider.Price, error) {
	a := strings.ToUpper(strings.TrimSpace(asset))
	m, err := p.GetPrices(ctx, []string{a})
	if err != nil {
		return provider.Price{}, err
	}
	price, ok := m[a]
	if !ok {
		return provider.Price{}, fmt.Errorf("coingecko response missing asset")
	}
	return price, nil
}

func (p *Provider) GetPrices(ctx context.Context, assets []string) (map[string]provider.Price, error) {
	ids := make([]string, 0, len(assets))
	assetByID := make(map[string]string, len(assets))
	for _, raw := range assets {
		a := strings.ToUpper(strings.TrimSpace(raw))
		if a == "" {
			continue
		}
		id, ok := p.assetToID[a]
		if !ok {
			return nil, fmt.Errorf("unsupported asset for coingecko: %s", a)
		}
		ids = append(ids, id)
		assetByID[id] = a
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("empty assets")
	}

	sort.Strings(ids)

	u, err := url.Parse(p.baseURL + "/simple/price")
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("ids", strings.Join(ids, ","))
	q.Set("vs_currencies", "inr")
	q.Set("include_last_updated_at", "true")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	if p.apiKey != "" {
		req.Header.Set("x-cg-pro-api-key", p.apiKey)
	}

	resp, err := httpclient.DoWithRetry(ctx, p.httpClient, req, p.retry)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("coingecko status %d", resp.StatusCode)
	}

	var body map[string]map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}

	out := make(map[string]provider.Price, len(assets))
	for id, row := range body {
		a, ok := assetByID[id]
		if !ok {
			continue
		}
		raw, ok := row["inr"]
		if !ok {
			continue
		}
		price, ok := raw.(float64)
		if !ok || price <= 0 {
			continue
		}

		ts := time.Now().UTC()
		if lu, ok := row["last_updated_at"].(float64); ok && lu > 0 {
			ts = time.Unix(int64(lu), 0).UTC()
		}

		out[a] = provider.Price{
			Asset:     a,
			Price:     price,
			Currency:  "INR",
			Timestamp: ts,
			Source:    p.Name(),
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("coingecko returned no prices")
	}
	return out, nil
}

func (p *Provider) GetUSDTINR(ctx context.Context) (float64, error) {
	price, err := p.GetPrice(ctx, "USDT")
	if err != nil {
		return 0, err
	}
	return price.Price, nil
}

