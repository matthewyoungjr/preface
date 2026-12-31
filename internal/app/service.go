// Package app holds the Wails services. They are thin wrappers over library.
package app

import (
	"context"
	"fmt"
	"net/url"

	"github.com/matthewyoungjr/preface/internal/book"
	"github.com/matthewyoungjr/preface/internal/importer/pdf"
	"github.com/matthewyoungjr/preface/internal/library"
	"github.com/matthewyoungjr/preface/internal/store"
)

// Service is what the frontend can call.
type Service struct {
	library *library.Library
	desktop Desktop
}

// Desktop is what the service needs from the window and the system.
type Desktop struct {
	OpenURL      func(address string) error
	OpenFolder   func(path string) error
	ReportImport func(library.ImportProgress)
	PaintWindow  func(theme string)
	ShowBookMenu func(BookMenu)
}

// BookMenu tells which items of the Book menu work now.
type BookMenu struct {
	IsOpen    bool `json:"isOpen"`
	CanSearch bool `json:"canSearch"`
	CanResize bool `json:"canResize"`
}

func NewService(l *library.Library, desktop Desktop) *Service {
	return &Service{library: l, desktop: desktop}
}

func (s *Service) ImportBooks(ctx context.Context, paths []string) ([]library.ImportResult, error) {
	return s.library.ImportBooks(ctx, paths, s.desktop.ReportImport)
}

func (s *Service) ListBooks(ctx context.Context) ([]store.BookSummary, error) {
	return s.library.ListBooks(ctx)
}

func (s *Service) BookInfo(ctx context.Context, bookID string) (store.BookInfo, error) {
	return s.library.BookInfo(ctx, bookID)
}

func (s *Service) SaveDetails(ctx context.Context, bookID string, details store.Details) error {
	return s.library.SaveDetails(ctx, bookID, details)
}

func (s *Service) KeepDetails(bookID string, details store.Details) {
	s.library.KeepDetails(bookID, details)
}

func (s *Service) TakeFinishing(ctx context.Context, bookID string) (bool, error) {
	return s.library.TakeFinishing(ctx, bookID)
}

func (s *Service) SetCover(ctx context.Context, bookID, imagePath string) error {
	return s.library.SetCover(ctx, bookID, imagePath)
}

func (s *Service) RemoveCover(ctx context.Context, bookID string) error {
	return s.library.RemoveCover(ctx, bookID)
}

func (s *Service) SetStatus(ctx context.Context, bookID string, status store.Status) error {
	return s.library.SetStatus(ctx, bookID, status)
}

func (s *Service) ListCollections(ctx context.Context) ([]store.Collection, error) {
	return s.library.Collections(ctx)
}

func (s *Service) AddCollection(ctx context.Context, name string) error {
	return s.library.AddCollection(ctx, name)
}

func (s *Service) RenameCollection(ctx context.Context, id, name string) error {
	return s.library.RenameCollection(ctx, id, name)
}

func (s *Service) RemoveCollection(ctx context.Context, id string) error {
	return s.library.RemoveCollection(ctx, id)
}

func (s *Service) PutInCollection(ctx context.Context, collectionID, bookID string, isIn bool) error {
	return s.library.PutInCollection(ctx, collectionID, bookID, isIn)
}

func (s *Service) RemoveBook(ctx context.Context, bookID string, withHighlights bool) error {
	return s.library.RemoveBook(ctx, bookID, withHighlights)
}

func (s *Service) OpenBook(ctx context.Context, bookID string) (library.OpenedBook, error) {
	return s.library.OpenBook(ctx, bookID)
}

func (s *Service) CloseBook(bookID string) {
	s.library.CloseBook(bookID)
}

// Repair tells how far the new conversion of old PDFs is.
func (s *Service) Repair() library.Repair {
	return s.library.Repair()
}

func (s *Service) LostHighlights(ctx context.Context) ([]store.LostHighlight, error) {
	return s.library.LostHighlights(ctx)
}

func (s *Service) ForgetLost(ctx context.Context) error {
	return s.library.ForgetLost(ctx)
}

func (s *Service) Section(ctx context.Context, sectionID string) (library.SectionContent, error) {
	return s.library.Section(ctx, sectionID)
}

func (s *Service) LanguageMenu(ctx context.Context, bookID, sectionID string, block int) (library.LanguageMenu, error) {
	return s.library.LanguageMenu(ctx, bookID, sectionID, block)
}

func (s *Service) ChooseLanguage(ctx context.Context, bookID, sectionID string, block int, forAll bool, language *string) error {
	return s.library.ChooseLanguage(ctx, bookID, sectionID, block, forAll, language)
}

func (s *Service) Note(ctx context.Context, bookID, key string) (string, error) {
	return s.library.Note(ctx, bookID, key)
}

// AddHighlight needs no quote. The library takes it from the stored text.
func (s *Service) AddHighlight(ctx context.Context, bookID string, selected book.Passage, color, note string) (library.Highlight, error) {
	return s.library.AddHighlight(ctx, bookID, selected, color, note)
}

func (s *Service) KeepHighlight(bookID string, selected book.Passage, color, note string) {
	s.library.KeepHighlight(bookID, selected, color, note)
}

func (s *Service) KeepNote(id, color, note string) {
	s.library.KeepNote(id, color, note)
}

func (s *Service) ChangeHighlight(ctx context.Context, id, color, note string) error {
	return s.library.ChangeHighlight(ctx, id, color, note)
}

func (s *Service) RemoveHighlight(ctx context.Context, id string) error {
	return s.library.RemoveHighlight(ctx, id)
}

// Notebook returns the highlights of all books that match the query.
func (s *Service) Notebook(ctx context.Context, query string) (library.Notebook, error) {
	return s.library.Notebook(ctx, query)
}

func (s *Service) ExportBook(ctx context.Context, bookID, path string) error {
	return s.library.ExportBook(ctx, bookID, path)
}

func (s *Service) ExportAll(ctx context.Context, folder string) (int, error) {
	return s.library.ExportAll(ctx, folder)
}

func (s *Service) AddBookmark(ctx context.Context, bookID string, place book.Position) (store.Bookmark, error) {
	return s.library.AddBookmark(ctx, bookID, place)
}

func (s *Service) RemoveBookmark(ctx context.Context, id string) error {
	return s.library.RemoveBookmark(ctx, id)
}

func (s *Service) Search(ctx context.Context, bookID, query string) (library.SearchResult, error) {
	return s.library.Search(ctx, bookID, query)
}

func (s *Service) PageText(ctx context.Context, sectionID string, page int) ([]pdf.Word, error) {
	return s.library.PageText(ctx, sectionID, page)
}

func (s *Service) ShowBookMenu(state BookMenu) {
	s.desktop.ShowBookMenu(state)
}

func (s *Service) SetLayout(ctx context.Context, bookID string, layout library.Layout) error {
	return s.library.SetLayout(ctx, bookID, layout)
}

func (s *Service) Settings(ctx context.Context) (store.Settings, error) {
	return s.library.Settings(ctx)
}

func (s *Service) SaveSettings(ctx context.Context, settings store.Settings) error {
	return s.library.SaveSettings(ctx, settings)
}

// PaintWindow gives the window the colour of a theme, because its edge shows while it changes size.
func (s *Service) PaintWindow(theme string) {
	s.desktop.PaintWindow(theme)
}

// SpaceUsed returns the size of the library, in bytes.
func (s *Service) SpaceUsed() (int64, error) {
	return s.library.SpaceUsed()
}

func (s *Service) ShowLibraryFolder() error {
	if err := s.desktop.OpenFolder(s.library.Folder()); err != nil {
		return fmt.Errorf("show library folder: %w", err)
	}
	return nil
}

// SavePosition returns at once. The library saves a moment later and logs a failure.
func (s *Service) SavePosition(bookID string, place book.Position) {
	s.library.SavePosition(bookID, place)
}

// OpenLink opens a web address from a book in the default browser.
func (s *Service) OpenLink(address string) error {
	link, err := url.Parse(address)
	if err != nil {
		return fmt.Errorf("read link: %w", err)
	}
	if link.Host == "" || link.Scheme != "http" && link.Scheme != "https" {
		return fmt.Errorf("refused to open %q: not a web address", address)
	}
	if err := s.desktop.OpenURL(link.String()); err != nil {
		return fmt.Errorf("open link: %w", err)
	}
	return nil
}
