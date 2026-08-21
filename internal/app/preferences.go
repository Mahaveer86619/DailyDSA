package app

import (
	"context"

	"dailydsa/internal/language"
	"dailydsa/internal/settings"
)

// LanguagePreference returns the user's saved language choice
// (internal/language.Names), defaulting to Go if none has ever been set —
// same default internal/language.Default's registry treats as the only
// fully-implemented one today.
func (a *App) LanguagePreference(ctx context.Context) string {
	v, ok, err := a.Settings.Get(ctx, settings.KeyLanguage)
	if err != nil || !ok || v == "" {
		return language.Go
	}
	return v
}

// SetLanguagePreference persists name as the user's language choice. Does
// not validate against language.Names — internal/tui's cycle-through-Names
// keybinding can never produce anything else, and rejecting an unknown
// value here would just be a second place to keep that list in sync.
func (a *App) SetLanguagePreference(ctx context.Context, name string) error {
	return a.Settings.Set(ctx, settings.KeyLanguage, name)
}
