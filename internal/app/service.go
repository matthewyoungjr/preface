// Package app holds the Wails services. They are thin wrappers over library.
package app

import (
	"context"
	"fmt"
	"net/url"

	"bookreader/internal/book"
	"bookreader/internal/library"
	"bookreader/internal/store"
)

// Service is what the frontend can call.
type Service struct {
	library *library.Library
	openURL func(address string) error
	report  func(library.ImportProgress)
}

func NewService(l *library.Library, openURL func(address string) error, report func(library.ImportProgress)) *Service {
	return &Service{library: l, openURL: openURL, report: report}
}

func (s *Service) ImportBooks(ctx context.Context, paths []string) ([]library.ImportResult, error) {
	return s.library.ImportBooks(ctx, paths, s.report)
}

func (s *Service) ListBooks(ctx context.Context) ([]store.BookSummary, error) {
	return s.library.ListBooks(ctx)
}

func (s *Service) RemoveBook(ctx context.Context, bookID string) error {
	return s.library.RemoveBook(ctx, bookID)
}

func (s *Service) OpenBook(ctx context.Context, bookID string) (library.OpenedBook, error) {
	return s.library.OpenBook(ctx, bookID)
}

func (s *Service) GetSection(ctx context.Context, sectionID string) (library.SectionContent, error) {
	return s.library.GetSection(ctx, sectionID)
}

// SavePosition returns at once. The library saves a moment later and logs a failure.
func (s *Service) SavePosition(_ context.Context, bookID string, place book.Position) {
	s.library.SavePosition(bookID, place)
}

// OpenLink opens a web address from a book in the default browser.
func (s *Service) OpenLink(_ context.Context, address string) error {
	link, err := url.Parse(address)
	if err != nil {
		return fmt.Errorf("read link: %w", err)
	}
	if link.Host == "" || link.Scheme != "http" && link.Scheme != "https" {
		return fmt.Errorf("refused to open %q: not a web address", address)
	}
	if err := s.openURL(link.String()); err != nil {
		return fmt.Errorf("open link: %w", err)
	}
	return nil
}
