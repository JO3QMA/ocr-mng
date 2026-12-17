package store

import "time"

// LLMModelNewBadgeMaxAge is how long the UI shows NEW after sync insert.
const LLMModelNewBadgeMaxAge = 30 * 24 * time.Hour

// LLMProviderModelShowsNewBadge reports whether the model list should show NEW.
func LLMProviderModelShowsNewBadge(m LLMProviderModel, now time.Time) bool {
	if !m.IsNew {
		return false
	}
	return now.Sub(m.CreatedAt) < LLMModelNewBadgeMaxAge
}
