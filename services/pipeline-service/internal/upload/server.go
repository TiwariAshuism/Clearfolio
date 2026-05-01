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
	"github.com/ashutoshkumar/crypto-app/shared/utils"
)

// Server provides true streaming CSV uploads using net/http.
type Server struct {
	Repo       *repository.Repository
	EventPub   *events.JSONEventPublisher
	Conv       normalizer.Converter
	JWTManager *utils.JWTManager
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/internal/pipeline/csv/upload", s.handleCSVUpload)
	return mux
}

func writeUploadJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *Server) handleCSVUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	if s.JWTManager == nil {
		writeUploadJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "server misconfigured (jwt)",
		})
		return
	}

	raw := r.Header.Get("Authorization")
	if raw == "" {
		writeUploadJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "authorization header is required",
		})
		return
	}
	const bearer = "Bearer "
	if !strings.HasPrefix(raw, bearer) {
		writeUploadJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "invalid authorization scheme",
		})
		return
	}

	token := strings.TrimSpace(strings.TrimPrefix(raw, bearer))
	claims, err := s.JWTManager.Verify(token)
	if err != nil {
		msg := "invalid or expired token"
		if err == utils.ErrExpiredToken {
			msg = "token expired"
		}
		writeUploadJSON(w, http.StatusUnauthorized, map[string]string{"error": msg})
		return
	}

	effectiveUID, err := utils.ResolveEffectiveUserID(
		claims,
		r.Header.Get("X-Act-As-User"),
	)
	if err != nil {
		writeUploadJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	wantStr := strings.TrimSpace(r.URL.Query().Get("user_id"))
	wantUID, err := strconv.ParseUint(wantStr, 10, 64)
	if err != nil || wantUID == 0 || wantUID != effectiveUID {
		writeUploadJSON(w, http.StatusForbidden, map[string]string{
			"error": "user_id mismatch or missing",
		})
		return
	}

	userID := strconv.FormatUint(effectiveUID, 10)

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeUploadJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid multipart form",
		})
		return
	}

	f, _, err := r.FormFile("file")
	if err != nil {
		writeUploadJSON(w, http.StatusBadRequest, map[string]string{"error": "missing file"})
		return
	}
	defer f.Close()

	rows, err := parser.ParseTradesCSV(f)
	if err != nil {
		writeUploadJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid csv"})
		return
	}

	queued := 0
	dupes := 0
	failed := 0

	for _, row := range rows {
		pt, err := parser.ParseBinanceTrade(parser.BinanceTrade{
			Symbol:          row.Symbol,
			Side:            row.Side,
			Price:           row.Price,
			Qty:             row.Qty,
			Commission:      row.Fee,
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
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": "ok",
		"queued": queued,
		"dupes":  dupes,
		"failed": failed,
	})
}
