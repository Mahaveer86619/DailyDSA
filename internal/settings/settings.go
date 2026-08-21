// Package settings is small persisted app state that isn't its own
// aggregate — the user's language preference, the active Dojo plan blob —
// backed by the `settings` key/value table (see
// internal/storage/migrations/0001_init.sql's comment on that table). BYOK
// provider keys are deliberately NOT here; those live in local
// config/env — see internal/config — so they never end up next to
// ordinary app state a user might reasonably back up or inspect.
package settings

import "context"

// Keys are the fixed set of settings rows the app reads/writes. Kept as
// constants rather than free-form strings so a typo doesn't silently
// create a new, never-read row.
const (
	KeyLanguage = "language_preference" // internal/language.Names value
	KeyDojoPlan = "dojo_plan"           // JSON-encoded internal/app.DojoPlan
)

// Repository is the storage-agnostic contract for reading/writing settings
// rows. ok is false (not an error) when the key has never been set —
// callers fall back to a default rather than treating that as failure.
type Repository interface {
	Get(ctx context.Context, key string) (value string, ok bool, err error)
	Set(ctx context.Context, key, value string) error
	// Delete removes key entirely, so a later Get reports ok == false — not
	// the same as Set(key, "") for callers that distinguish "never set"
	// from "explicitly cleared" (see internal/app.ClearDojoPlan).
	Delete(ctx context.Context, key string) error
}
