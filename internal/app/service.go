// Package app holds the Wails services. They are thin wrappers over library.
package app

import (
	"context"
	"fmt"
	"net/url"
)

// Service is what the frontend can call.
type Service struct {
	openURL func(address string) error
}

func NewService(openURL func(address string) error) *Service {
	return &Service{openURL: openURL}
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
