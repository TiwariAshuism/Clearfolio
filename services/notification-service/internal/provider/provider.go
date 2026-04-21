package provider

import "context"

type Provider interface {
	Send(ctx context.Context, userID string, title string, body string) error
}

