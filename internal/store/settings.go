package store

import (
	"context"
	"fmt"
)

// Settings apply to every book. The database refuses a value that is not listed here.
type Settings struct {
	// Theme is "system", "paper", "mist" or "night". With "system" the frontend follows macOS.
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
	ColorCode    bool `json:"colorCode"`
	// OpenLastBook skips the library at the start.
	OpenLastBook bool `json:"openLastBook"`
	// HideControls fades the toolbar when a page turns.
	HideControls    bool `json:"hideControls"`
	ShowMinutesLeft bool `json:"showMinutesLeft"`
	// LibraryView is "covers" or "list".
	LibraryView string `json:"libraryView"`
	// LibrarySort is the column that sorts the list: "title", "author", "collection", "progress" or "lastRead".
	LibrarySort       string `json:"librarySort"`
	LibraryDescending bool   `json:"libraryDescending"`
	// HighlightColor is the last colour that the reader chose: "blue", "amber" or "rose".
	HighlightColor string `json:"highlightColor"`
}

func (s *Store) Settings(ctx context.Context) (Settings, error) {
	var settings Settings
	err := s.db.QueryRowContext(ctx, `
		SELECT theme, text_size, typeface, spacing, pages, long_lines, line_numbers, reading_ruler,
			color_code, open_last_book, hide_controls, show_minutes_left,
			library_view, library_sort, library_descending, highlight_color
		FROM settings`).
		Scan(&settings.Theme, &settings.TextSize, &settings.Typeface, &settings.Spacing,
			&settings.Pages, &settings.LongLines, &settings.LineNumbers, &settings.ReadingRuler,
			&settings.ColorCode, &settings.OpenLastBook, &settings.HideControls, &settings.ShowMinutesLeft,
			&settings.LibraryView, &settings.LibrarySort, &settings.LibraryDescending, &settings.HighlightColor)
	if err != nil {
		return Settings{}, fmt.Errorf("load settings: %w", err)
	}
	return settings, nil
}

func (s *Store) SaveSettings(ctx context.Context, settings Settings) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE settings SET theme = ?, text_size = ?, typeface = ?, spacing = ?, pages = ?, long_lines = ?, line_numbers = ?, reading_ruler = ?,
			color_code = ?, open_last_book = ?, hide_controls = ?, show_minutes_left = ?,
			library_view = ?, library_sort = ?, library_descending = ?, highlight_color = ?`,
		settings.Theme, settings.TextSize, settings.Typeface, settings.Spacing,
		settings.Pages, settings.LongLines, settings.LineNumbers, settings.ReadingRuler,
		settings.ColorCode, settings.OpenLastBook, settings.HideControls, settings.ShowMinutesLeft,
		settings.LibraryView, settings.LibrarySort, settings.LibraryDescending, settings.HighlightColor)
	if err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	return nil
}
