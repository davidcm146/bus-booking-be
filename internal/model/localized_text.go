package model

// LocalizedText is a translated value keyed by locale, e.g. {"vi": "...", "en": "..."}.
// Store it in a jsonb column as jsonb.JSON[LocalizedText].
type LocalizedText map[string]string
