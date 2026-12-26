package store

import (
	"context"
	"fmt"
)

// Settings apply to every book. The database refuses a value that is not listed here.
type Settings struct {
	// Theme is "paper", "mist" or "night".
	Theme string `json:"theme"`
	// TextSize is in pixels, from 15 to 28.
	TextSize int `json:"textSize"`
	// Typeface is "serif" or "sans".
	Typeface string `json:"typeface"`
	// Spacing is "tight", "normal" or "open".
	Spacing string `json:"spacing"`
	// Pages is how many pages a wide window shows, 1 or 2.
	Pages int `json:"pages"`
	// LongLines tells what a long line of code does, "scroll" or "wrap".
	LongLines   string `json:"longLines"`
	LineNumbers bool   `json:"lineNumbers"`
	// ReadingRuler dims all lines but three.
	ReadingRuler bool `json:"readingRuler"`
}

func (s *Store) Settings(ctx context.Context) (Settings, error) {
	var settings Settings
	err := s.db.QueryRowContext(ctx, "SELECT theme, text_size, typeface, spacing, pages, long_lines, line_numbers, reading_ruler FROM settings").
		Scan(&settings.Theme, &settings.TextSize, &settings.Typeface, &settings.Spacing, &settings.Pages, &settings.LongLines, &settings.LineNumbers, &settings.ReadingRuler)
	if err != nil {
		return Settings{}, fmt.Errorf("load settings: %w", err)
	}
	return settings, nil
}

func (s *Store) SaveSettings(ctx context.Context, settings Settings) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE settings SET theme = ?, text_size = ?, typeface = ?, spacing = ?, pages = ?, long_lines = ?, line_numbers = ?, reading_ruler = ?`,
		settings.Theme, settings.TextSize, settings.Typeface, settings.Spacing, settings.Pages, settings.LongLines, settings.LineNumbers, settings.ReadingRuler)
	if err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	return nil
}
