package abtest

import (
	"context"
	"crypto/sha256"
	"encoding/binary"

	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/model"
	"github.com/ashutoshkumar/crypto-app/services/notification-service/internal/repository"
	"github.com/jackc/pgx/v5"
)

type ABTestEngine struct {
	repo *repository.Repository
}

func NewABTestEngine(repo *repository.Repository) *ABTestEngine {
	return &ABTestEngine{repo: repo}
}

func (e *ABTestEngine) AssignVariant(ctx context.Context, tx pgx.Tx, userID, experimentID string) (string, error) {
	// 1. Check existing assignment
	assignment, err := e.repo.GetAssignment(ctx, userID, experimentID)
	if err != nil {
		return "", err
	}
	if assignment != nil {
		return assignment.Variant, nil
	}

	// 2. Check if experiment is active
	exp, err := e.repo.GetActiveExperiment(ctx, experimentID)
	if err != nil {
		return "", err
	}
	if exp == nil {
		return "control", nil // Default to control if no active experiment
	}

	// 3. Deterministic assignment using hash
	hash := sha256.Sum256([]byte(userID + experimentID))
	val := binary.BigEndian.Uint32(hash[:4])
	percentile := val % 100

	variant := "A"
	if percentile >= 50 {
		variant = "B"
	}

	// 4. Store assignment
	err = e.repo.InsertAssignment(ctx, tx, &model.Assignment{
		UserID:       userID,
		ExperimentID: experimentID,
		Variant:      variant,
	})
	if err != nil {
		return "", err
	}

	return variant, nil
}

func (e *ABTestEngine) GetMessageForVariant(insight *model.Insight, variant string) (string, string) {
	title := insight.Title
	body := insight.Description

	if variant == "B" {
		// Example variation for variant B
		title = "🚀 " + title
		body = body + " Check it out now!"
	}

	return title, body
}
