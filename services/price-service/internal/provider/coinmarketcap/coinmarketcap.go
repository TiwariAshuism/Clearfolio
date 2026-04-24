package coinmarketcap

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/price-service/internal/provider/httpclient"
)

type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

type Options struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

func New(opts Options) *Client {
	c := opts.HTTP
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	base := opts.BaseURL
	if base == "" {
		base = "https://pro-api.coinmarketcap.com"
	}
	return &Client{baseURL: base, apiKey: opts.APIKey, http: c}
}

func (c *Client) Name() string { return "coinmarketcap" }

func (c *Client) MapSymbolToID(ctx context.Context, symbol string) (int, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return 0, err
	}
	u.Path = "/v1/cryptocurrency/map"
	q := u.Query()
	q.Set("symbol", symbol)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/json")
	if c.apiKey != "" {
		req.Header.Set("X-CMC_PRO_API_KEY", c.apiKey)
	}

	resp, err := httpclient.DoWithRetry(ctx, c.http, req, httpclient.DefaultRetryConfig())
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return 0, fmt.Errorf("cmc map: http %d: %s", resp.StatusCode, string(b))
	}

	var out struct {
		Status struct {
			ErrorCode int    `json:"error_code"`
			ErrorMsg  string `json:"error_message"`
		} `json:"status"`
		Data []struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, err
	}
	if out.Status.ErrorCode != 0 {
		return 0, fmt.Errorf("cmc map: %s", out.Status.ErrorMsg)
	}
	if len(out.Data) == 0 || out.Data[0].ID <= 0 {
		return 0, fmt.Errorf("cmc map: id not found for %s", symbol)
	}
	return out.Data[0].ID, nil
}

// QuotesHistorical returns a time series of quote snapshots for a CMC numeric id.
// interval examples: "hourly" | "daily".
func (c *Client) QuotesHistorical(
	ctx context.Context,
	id int,
	timeStart time.Time,
	timeEnd time.Time,
	interval string,
	convert string,
) ([]model.HistoricalPoint, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, err
	}
	u.Path = "/v3/cryptocurrency/quotes/historical"
	q := u.Query()
	q.Set("id", strconv.Itoa(id))
	q.Set("time_start", timeStart.UTC().Format("2006-01-02"))
	q.Set("time_end", timeEnd.UTC().Format("2006-01-02"))
	if interval != "" {
		q.Set("interval", interval)
	}
	if convert != "" {
		q.Set("convert", convert)
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if c.apiKey != "" {
		req.Header.Set("X-CMC_PRO_API_KEY", c.apiKey)
	}

	resp, err := httpclient.DoWithRetry(ctx, c.http, req, httpclient.DefaultRetryConfig())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("cmc quotes historical: http %d: %s", resp.StatusCode, string(b))
	}

	var out struct {
		Status struct {
			ErrorCode int    `json:"error_code"`
			ErrorMsg  string `json:"error_message"`
		} `json:"status"`
		Data []struct {
			Symbol string `json:"symbol"`
			Quotes []struct {
				Timestamp string `json:"timestamp"`
				Quote     map[string]struct {
					Price float64 `json:"price"`
				} `json:"quote"`
			} `json:"quotes"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	if out.Status.ErrorCode != 0 {
		return nil, fmt.Errorf("cmc quotes historical: %s", out.Status.ErrorMsg)
	}
	if len(out.Data) == 0 {
		return nil, fmt.Errorf("cmc quotes historical: empty data")
	}

	points := make([]model.HistoricalPoint, 0, len(out.Data[0].Quotes))
	for _, qv := range out.Data[0].Quotes {
		ts, err := time.Parse(time.RFC3339Nano, qv.Timestamp)
		if err != nil {
			// best-effort parsing, skip malformed entries
			continue
		}
		row, ok := qv.Quote[convert]
		if !ok {
			continue
		}
		points = append(points, model.HistoricalPoint{
			Timestamp: ts.UTC(),
			Price:     row.Price,
			Currency:  convert,
			Source:    c.Name(),
		})
	}
	return points, nil
}

