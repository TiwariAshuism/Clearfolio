package provider

import (
	"context"
	"log/slog"
)

type MockProvider struct {
	log *slog.Logger
}

func NewMockProvider(log *slog.Logger) *MockProvider {
	if log == nil {
		log = slog.Default()
	}
	return &MockProvider{log: log}
}

func (p *MockProvider) Send(ctx context.Context, userID string, title string, body string) error {
	_ = ctx
	p.log.Info("mock push send", "user_id", userID, "title", title, "body", body)
	return nil
}

