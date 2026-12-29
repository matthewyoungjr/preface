package library

import (
	"context"

	"github.com/matthewyoungjr/preface/internal/store"
)

func (l *Library) Settings(ctx context.Context) (store.Settings, error) {
	return l.store.Settings(ctx)
}

func (l *Library) SaveSettings(ctx context.Context, settings store.Settings) error {
	return l.store.SaveSettings(ctx, settings)
}
