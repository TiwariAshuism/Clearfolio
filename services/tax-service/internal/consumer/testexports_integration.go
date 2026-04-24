//go:build integration

package consumer

import (
	"context"

	"github.com/ashutoshkumar/crypto-app/services/tax-service/calculator"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/insights"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/repository"
	"github.com/ashutoshkumar/crypto-app/services/tax-service/internal/rules"
	"github.com/jackc/pgx/v5"
)

// ApplyIncrementalForIntegrationTest exposes incremental application logic for
// recompute-vs-incremental parity integration tests.
func ApplyIncrementalForIntegrationTest(
	ctx context.Context,
	tx pgx.Tx,
	repo *repository.TaxRepository,
	ruleEngine *rules.IndiaVDA,
	insightEngine *insights.Engine,
	pub Publisher,
	entry calculator.LedgerEntry,
	isTaxable bool,
) error {
	return applyIncremental(ctx, tx, repo, ruleEngine, insightEngine, pub, entry, isTaxable, true)
}

