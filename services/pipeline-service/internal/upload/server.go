package upload

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/events"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/normalizer"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/parser"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/pipeline-service/internal/service"
)

// Server provides true streaming CSV upload using net/http.
// This exists because GoFr's Request abstraction doesn't expose raw multipart streams.
type Server struct {
	Repo     *repository.Repository
	EventPub *events.JSONEventPublisher
	Conv     normalizer.Converter
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/internal/pipeline/csv/upload", s.handleCSVUpload)
	return mux
}

func (s *Server) handleCSVUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	if userID == "" {
		http.Error(w, "missing user_id", http.StatusBadRequest)
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "invalid multipart form", http.StatusBadRequest)
		return
	}

	f, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "missing file", http.StatusBadRequest)
		return
	}
	defer f.Close()

	rows, err := parser.ParseTradesCSV(f)
	if err != nil {
		http.Error(w, "invalid csv", http.StatusBadRequest)
		return
	}

	queued := 0
	dupes := 0
	failed := 0

	for _, row := range rows {
		pt, err := parser.ParseBinanceTrade(parser.BinanceTrade{
			Symbol:          row.Symbol,
			Side:            row.Side,
			Price:           floatToString(row.Price),
			Qty:             floatToString(row.Qty),
			Commission:      floatToString(row.Fee),
			CommissionAsset: row.FeeAsset,
			OrderID:         row.OrderID,
			TradeID:         row.TradeID,
		}, row.Timestamp)
		if err != nil {
			failed++
			continue
		}
		pt.FeeValueInINR = row.FeeValueInINR

		txNorm, err := normalizer.FromParsedTrade(userID, "csv", pt, s.Conv)
		if err != nil {
			failed++
			continue
		}

		status, err := service.EnqueueTransaction(r.Context(), s.Repo, s.EventPub, txNorm)
		if err != nil {
			failed++
			continue
		}
		if status == "duplicate" {
			dupes++
			continue
		}
		if status == "queued" {
			queued++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": "ok",
		"queued": queued,
		"dupes":  dupes,
		"failed": failed,
	})
}

func floatToString(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

