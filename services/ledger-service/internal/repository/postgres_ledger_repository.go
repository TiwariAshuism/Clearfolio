package repository

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/ledger-service/internal/repository/ledgersql"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LedgerRepository struct {
	pool *pgxpool.Pool
	q    *ledgersql.Queries
}

func NewPostgresLedgerRepository(pool *pgxpool.Pool) *LedgerRepository {
	return &LedgerRepository{
		pool: pool,
		q:    ledgersql.New(pool),
	}
}

type IngestTransactionInput struct {
	ID         string
	UserID     string
	Type       string
	GroupID    string
	Asset      string
	AmountText string
	PriceText  string
	ValueINRPaise int64
	FeeText    string
	FeeAsset   string
	FeeValueINRPaise int64
	Timestamp  time.Time
	Description string
	Category    string
	Source      string
	Counterparty string
	MetadataJSON []byte
}

var ErrInvalidTransaction = errors.New("invalid transaction payload")

func (r *LedgerRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.pool.Begin(ctx)
}

func (r *LedgerRepository) TimelineByUserID(ctx context.Context, userID string) ([]ledgersql.LedgerEntry, error) {
	return r.q.ListLedgerEntriesByUserID(ctx, userID)
}

func (r *LedgerRepository) TimelineByUserIDAndRange(ctx context.Context, userID string, from time.Time, to time.Time) ([]ledgersql.LedgerEntry, error) {
	return r.q.ListLedgerEntriesByUserIDAndRange(ctx, ledgersql.ListLedgerEntriesByUserIDAndRangeParams{
		UserID: userID,
		OccurredAt: pgtype.Timestamptz{Time: from.UTC(), Valid: true},
		OccurredAt_2: pgtype.Timestamptz{Time: to.UTC(), Valid: true},
	})
}

func (r *LedgerRepository) CashflowByUserID(ctx context.Context, userID string) (ledgersql.GetCashflowByUserIDRow, error) {
	return r.q.GetCashflowByUserID(ctx, userID)
}

func (r *LedgerRepository) CashflowByUserIDAndRange(ctx context.Context, userID string, from time.Time, to time.Time) (ledgersql.GetCashflowByUserIDAndRangeRow, error) {
	return r.q.GetCashflowByUserIDAndRange(ctx, ledgersql.GetCashflowByUserIDAndRangeParams{
		UserID: userID,
		OccurredAt: pgtype.Timestamptz{Time: from.UTC(), Valid: true},
		OccurredAt_2: pgtype.Timestamptz{Time: to.UTC(), Valid: true},
	})
}

func (r *LedgerRepository) DailySummaryByUserID(ctx context.Context, userID string, dayStart time.Time) (ledgersql.GetDailySummaryByUserIDAndDayRow, error) {
	from := dayStart.UTC()
	to := from.Add(24 * time.Hour)
	return r.q.GetDailySummaryByUserIDAndDay(ctx, ledgersql.GetDailySummaryByUserIDAndDayParams{
		UserID: userID,
		OccurredAt: pgtype.Timestamptz{Time: from, Valid: true},
		OccurredAt_2: pgtype.Timestamptz{Time: to, Valid: true},
	})
}

func (r *LedgerRepository) AddDeadLetter(ctx context.Context, topic string, key string, payload []byte, errMsg string) error {
	now := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	id := uuid.New()
	var pgID pgtype.UUID
	copy(pgID.Bytes[:], id[:])
	pgID.Valid = true

	msgKey := pgtype.Text{}
	if key != "" {
		msgKey = pgtype.Text{String: key, Valid: true}
	}

	// metadata/payload columns are JSONB in SQL, sqlc uses []byte.
	return r.q.AddLedgerDeadLetter(ctx, ledgersql.AddLedgerDeadLetterParams{
		ID:         pgID,
		Topic:      topic,
		MessageKey: msgKey,
		Payload:    payload,
		Error:      errMsg,
		CreatedAt:  now,
	})
}

func (r *LedgerRepository) IngestTransaction(ctx context.Context, db pgx.Tx, in IngestTransactionInput) error {
	if in.ID == "" || in.UserID == "" {
		return ErrInvalidTransaction
	}
	if in.Type != "BUY" && in.Type != "SELL" && in.Type != "DEPOSIT" && in.Type != "WITHDRAWAL" && in.Type != "TRANSFER" &&
		in.Type != "AIRDROP" && in.Type != "STAKE_REWARD" && in.Type != "MINING_REWARD" {
		return ErrInvalidTransaction
	}
	if in.Asset == "" || in.FeeAsset == "" {
		return ErrInvalidTransaction
	}
	if strings.TrimSpace(in.AmountText) == "" || in.ValueINRPaise <= 0 {
		return ErrInvalidTransaction
	}
	if (in.Type == "BUY" || in.Type == "SELL") && strings.TrimSpace(in.PriceText) == "" {
		// SWAP legs are normalized into BUY/SELL without a meaningful price.
		if strings.ToUpper(strings.TrimSpace(in.Category)) != "SWAP" {
			return ErrInvalidTransaction
		}
	}

	q := r.q.WithTx(db)

	exists, err := q.LedgerEntryExistsByReference(ctx, in.ID)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	groupID := in.ID
	if strings.TrimSpace(in.GroupID) != "" {
		groupID = strings.TrimSpace(in.GroupID)
	}
	now := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	occurred := pgtype.Timestamptz{Time: in.Timestamp.UTC(), Valid: true}

	desc := pgtype.Text{}
	if in.Description != "" {
		desc = pgtype.Text{String: in.Description, Valid: true}
	}
	cat := pgtype.Text{}
	if in.Category != "" {
		cat = pgtype.Text{String: in.Category, Valid: true}
	}
	src := pgtype.Text{}
	if in.Source != "" {
		src = pgtype.Text{String: in.Source, Valid: true}
	}
	cp := pgtype.Text{}
	if in.Counterparty != "" {
		cp = pgtype.Text{String: in.Counterparty, Valid: true}
	}
	meta := in.MetadataJSON
	if len(meta) == 0 {
		baseMeta, err := json.Marshal(map[string]any{
			"transaction_type": in.Type,
		})
		if err != nil {
			return err
		}
		meta = baseMeta
	}

	// Helper to build numeric from decimal string.
	toNumericText := func(s string) (pgtype.Numeric, error) {
		var n pgtype.Numeric
		return n, n.Scan(strings.TrimSpace(s))
	}
	toNumericPaise := func(paise int64) (pgtype.Numeric, error) {
		var n pgtype.Numeric
		// store value_in_inr as rupees decimal with 2dp
		return n, n.Scan(strconv.FormatFloat(float64(paise)/100.0, 'f', 2, 64))
	}

	// Supported mappings:
	// - BUY/SELL: INR leg + asset leg + optional fee
	// - DEPOSIT/WITHDRAWAL: asset leg + optional fee (no INR leg)
	// - TRANSFER: outflow asset + inflow asset (net zero) + optional fee

	var fiatType, assetType string
	switch in.Type {
	case "BUY":
		fiatType = "OUTFLOW"
		assetType = "INFLOW"
	case "SELL":
		fiatType = "INFLOW"
		assetType = "OUTFLOW"
	case "DEPOSIT":
		assetType = "INFLOW"
	case "WITHDRAWAL":
		assetType = "OUTFLOW"
	case "TRANSFER":
		assetType = "TRANSFER"
	case "AIRDROP", "STAKE_REWARD", "MINING_REWARD":
		assetType = "INFLOW"
	}

	makeUUID := func() pgtype.UUID {
		u := uuid.New()
		var out pgtype.UUID
		copy(out.Bytes[:], u[:])
		out.Valid = true
		return out
	}

	valueInINRNum, err := toNumericPaise(in.ValueINRPaise)
	if err != nil {
		return ErrInvalidTransaction
	}
	feeNum := pgtype.Numeric{}
	if strings.TrimSpace(in.FeeText) != "" {
		feeNum, err = toNumericText(in.FeeText)
		if err != nil {
			return ErrInvalidTransaction
		}
	}
	if err != nil {
		return ErrInvalidTransaction
	}
	feeValueInINRNum := pgtype.Numeric{}
	if in.FeeValueINRPaise > 0 {
		feeValueInINRNum, err = toNumericPaise(in.FeeValueINRPaise)
		if err != nil {
			return ErrInvalidTransaction
		}
	}
	if err != nil {
		return ErrInvalidTransaction
	}
	assetAmtNum, err := toNumericText(in.AmountText)
	if err != nil {
		return ErrInvalidTransaction
	}

	if in.Type == "BUY" || in.Type == "SELL" {
		// Fiat entry (asset = INR; value_in_inr = value_in_inr)
		if _, err := q.CreateLedgerEntry(ctx, ledgersql.CreateLedgerEntryParams{
			ID:          makeUUID(),
			UserID:      in.UserID,
			EntryType:   fiatType,
			Asset:       "INR",
			Amount:      valueInINRNum,
			ValueInInr:  valueInINRNum,
			ReferenceID: in.ID,
			GroupID:     groupID,
			OccurredAt:  occurred,
			CreatedAt:   now,
			Description: desc,
			Category:    cat,
			Source:      src,
			Counterparty: cp,
			Metadata:    meta,
		}); err != nil {
			return err
		}
	}

	if in.Type != "TRANSFER" {
		// Asset entry.
		if _, err := q.CreateLedgerEntry(ctx, ledgersql.CreateLedgerEntryParams{
			ID:          makeUUID(),
			UserID:      in.UserID,
			EntryType:   assetType,
			Asset:       in.Asset,
			Amount:      assetAmtNum,
			ValueInInr:  valueInINRNum,
			ReferenceID: in.ID,
			GroupID:     groupID,
			OccurredAt:  occurred,
			CreatedAt:   now,
			Description: desc,
			Category:    cat,
			Source:      src,
			Counterparty: cp,
			Metadata:    meta,
		}); err != nil {
			return err
		}
	} else {
		// Transfer: outflow and inflow entries to keep timeline clear.
		if _, err := q.CreateLedgerEntry(ctx, ledgersql.CreateLedgerEntryParams{
			ID:          makeUUID(),
			UserID:      in.UserID,
			EntryType:   "OUTFLOW",
			Asset:       in.Asset,
			Amount:      assetAmtNum,
			ValueInInr:  valueInINRNum,
			ReferenceID: in.ID,
			GroupID:     groupID,
			OccurredAt:  occurred,
			CreatedAt:   now,
			Description: desc,
			Category:    cat,
			Source:      src,
			Counterparty: cp,
			Metadata:    meta,
		}); err != nil {
			return err
		}
		if _, err := q.CreateLedgerEntry(ctx, ledgersql.CreateLedgerEntryParams{
			ID:          makeUUID(),
			UserID:      in.UserID,
			EntryType:   "INFLOW",
			Asset:       in.Asset,
			Amount:      assetAmtNum,
			ValueInInr:  valueInINRNum,
			ReferenceID: in.ID,
			GroupID:     groupID,
			OccurredAt:  occurred,
			CreatedAt:   now,
			Description: desc,
			Category:    cat,
			Source:      src,
			Counterparty: cp,
			Metadata:    meta,
		}); err != nil {
			return err
		}
	}

	// Fee entry (asset = fee_asset; value_in_inr = fee_value_in_inr_paise)
	if strings.TrimSpace(in.FeeText) != "" && in.FeeValueINRPaise > 0 {
		if _, err := q.CreateLedgerEntry(ctx, ledgersql.CreateLedgerEntryParams{
			ID:          makeUUID(),
			UserID:      in.UserID,
			EntryType:   "FEE",
			Asset:       in.FeeAsset,
			Amount:      feeNum,
			ValueInInr:  feeValueInINRNum,
			ReferenceID: in.ID,
			GroupID:     groupID,
			OccurredAt:  occurred,
			CreatedAt:   now,
			Description: desc,
			Category:    cat,
			Source:      src,
			Counterparty: cp,
			Metadata:    meta,
		}); err != nil {
			return err
		}
	}

	return nil
}


