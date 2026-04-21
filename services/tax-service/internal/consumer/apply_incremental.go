package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/calculator"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/insights"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/rules"
	"github.com/jackc/pgx/v5"
)

type TaxCalculatedEvent struct {
	UserID        string `json:"user_id"`
	Asset         string `json:"asset"`
	SellEntryID   string `json:"sell_entry_id"`
	ProfitPaise   int64  `json:"profit_paise"`
	TaxPaise      int64  `json:"tax_paise"`
	TDSPaise      int64  `json:"tds_paise"`
	SellTimestamp string `json:"sell_timestamp"`
}

func applyIncremental(
	ctx context.Context,
	tx pgx.Tx,
	repo *repository.TaxRepository,
	ruleEngine *rules.IndiaVDA,
	insightEngine *insights.Engine,
	pub Publisher,
	entry calculator.LedgerEntry,
) error {
	openLots, err := repo.ListOpenLotsForUpdate(ctx, tx, entry.UserID, entry.Asset)
	if err != nil {
		return err
	}

	engine := calculator.NewFIFOEngine()
	engine.SetLots(entry.Asset, openLotRowsToLots(openLots))

	matches, unmatched, err := engine.ApplyEntry(entry)
	if err != nil {
		return err
	}

	var totalProfit int64
	var totalTax int64
	var totalTDS int64
	if entry.Type == calculator.LedgerEntrySell && len(unmatched) > 0 {
		for _, u := range unmatched {
			if err := repo.InsertUnmatchedSell(ctx, tx, repository.UnmatchedSellInsert{
				UserID:        u.UserID,
				Asset:         u.Asset,
				SellEntryID:   u.SellEntryID,
				OccurredAt:    u.Timestamp,
				QtyText:       ratToNumericString(u.Quantity, 18),
				ProceedsPaise: u.ProceedsINRPaise,
				FeePaise:      u.FeeINRPaise,
			}); err != nil {
				return err
			}
		}
	}

	for _, m := range matches {
		res := ruleEngine.Compute(m.ProfitINRPaise, m.ProceedsINRPaise)
		totalProfit += m.ProfitINRPaise
		totalTax += res.TaxPaise
		totalTDS += res.TDSPaise

		if err := repo.InsertRealizedGain(ctx, tx, repository.RealizedGainInsert{
			UserID:         m.UserID,
			Asset:          m.Asset,
			SellEntryID:    m.SellEntryID,
			BuyEntryID:     m.BuyEntryID,
			MatchedQtyText: ratToNumericString(m.Quantity, 18),
			ProceedsPaise:  m.ProceedsINRPaise,
			CostPaise:      m.CostINRPaise,
			FeePaise:       m.FeeINRPaise,
			ProfitPaise:    m.ProfitINRPaise,
			SellOccurredAt: m.SellTimestamp,
			BuyOccurredAt:  m.BuyTimestamp,
			TaxPaise:       res.TaxPaise,
			TDSPaise:       res.TDSPaise,
		}); err != nil {
			return err
		}

		// Maintain cached summaries by SELL year/month.
		if err := repo.AddToSummary(
			ctx, tx, entry.UserID, m.SellTimestamp,
			m.ProceedsINRPaise, m.ProfitINRPaise, res.TaxPaise, res.TDSPaise,
		); err != nil {
			return err
		}
	}

	// Persist updated open lots for this asset.
	newLots := lotsToOpenLotRows(entry.Asset, engine.Lots(entry.Asset))
	if err := repo.ReplaceOpenLots(ctx, tx, entry.UserID, entry.Asset, newLots); err != nil {
		return err
	}

	// Emit insight + tax.calculated on SELL.
	if entry.Type == calculator.LedgerEntrySell {
		if err := insightEngine.OnSell(ctx, tx, entry.UserID, entry.ID, totalProfit, totalTax, totalTDS); err != nil {
			return err
		}

		if pub != nil {
			ev := TaxCalculatedEvent{
				UserID:        entry.UserID,
				Asset:         entry.Asset,
				SellEntryID:   entry.ID,
				ProfitPaise:   totalProfit,
				TaxPaise:      totalTax,
				TDSPaise:      totalTDS,
				SellTimestamp: entry.Timestamp.UTC().Format(time.RFC3339Nano),
			}
			b, err := json.Marshal(ev)
			if err != nil {
				return err
			}
			key := fmt.Sprintf("%s:%s", entry.UserID, entry.ID)
			if err := repo.OutboxEnqueue(ctx, tx, TopicTaxCalculated, &key, b); err != nil {
				return err
			}
		}
	}

	return nil
}

func openLotRowsToLots(rows []repository.OpenLotRow) []*calculator.BuyLot {
	out := make([]*calculator.BuyLot, 0, len(rows))
	for _, r := range rows {
		q := new(big.Rat)
		if _, ok := q.SetString(r.QtyRemainingText); !ok {
			continue
		}
		out = append(out, &calculator.BuyLot{
			EntryID:        r.BuyEntryID,
			Timestamp:      r.BuyOccurredAt,
			QuantityRem:    q,
			CostRemINRPaise: r.CostRemainingPaise,
		})
	}
	return out
}

func lotsToOpenLotRows(asset string, lots []*calculator.BuyLot) []repository.OpenLotRow {
	out := make([]repository.OpenLotRow, 0, len(lots))
	for _, l := range lots {
		out = append(out, repository.OpenLotRow{
			BuyEntryID:        l.EntryID,
			Asset:             asset,
			BuyOccurredAt:     l.Timestamp,
			QtyRemainingText:  ratToNumericString(l.QuantityRem, 18),
			CostRemainingPaise: l.CostRemINRPaise,
		})
	}
	return out
}

func ratToNumericString(r *big.Rat, scale int) string {
	if r == nil {
		return "0"
	}
	if scale < 0 {
		scale = 18
	}
	return r.FloatString(scale)
}

