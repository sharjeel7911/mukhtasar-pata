package server

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/sharjeel7911/mukhtasar-pata/internal/shortcode"
	"github.com/sharjeel7911/mukhtasar-pata/internal/store"
)

var (
	ErrInvalidURL    = errors.New("invalid URL")
	ErrInvalidExpiry = errors.New("expiry must be between 1 and 365 days")
)

/*
	====================================================================================================
*/

// createRequest represents the structure of the request payload for creating a new shortened link.
type createRequest struct {
	URL    string `json:"url"`
	Alias  string `json:"alias,omitempty"`
	Expiry int    `json:"expiry,omitempty"`
}

// ValidateURL validates the provided URL and returns a normalized version of it or an error if it's invalid.
func (s *Server) ValidateURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("%w: URL cannot be empty", ErrInvalidURL)
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	if len(raw) > 2048 {
		return "", fmt.Errorf("%w: URL exceeds maximum length of 2048 characters", ErrInvalidURL)
	}
	parsedURL, err := url.Parse(raw)
	if err != nil || parsedURL.Host == "" {
		return "", fmt.Errorf("%w: not a valid web address", ErrInvalidURL)
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return "", fmt.Errorf("%w: only http and https schemes are allowed", ErrInvalidURL)
	}
	if strings.EqualFold(parsedURL.Host, s.host) {
		return "", fmt.Errorf("%w: cannot shorten a `mukhtasar` link", ErrInvalidURL)
	}
	return parsedURL.String(), nil
}

// createLink creates a new shortened link based on the provided request data.
func (s *Server) createLink(req createRequest) (store.Link, error) {
	target, err := s.ValidateURL(req.URL)
	if err != nil {
		return store.Link{}, err
	}
	if req.Expiry < 0 || req.Expiry > 365 {
		return store.Link{}, ErrInvalidExpiry
	}
	// Create a new Link object with the validated URL and current timestamp
	link := store.Link{
		URL:       target,
		CreatedAt: time.Now().UTC(),
	}
	// Set the expiration time if provided
	if req.Expiry > 0 {
		expiryTime := link.CreatedAt.AddDate(0, 0, req.Expiry)
		link.ExpiresAt = &expiryTime
	}

	// If an alias is provided, validate it and attempt to create the link with that alias.
	if req.Alias != "" {
		if err := shortcode.ValidateAlias(req.Alias); err != nil {
			return store.Link{}, err
		}
		link.Code = req.Alias
		// Attempt to create the link with the provided alias. If it fails due to the alias being taken, return an error.
		if err := s.store.CreateLink(link); err != nil {
			return store.Link{}, err
		}
		return link, nil
	}
	// If no alias is provided, generate a random code and attempt to create the link.
	for attempts := 0; attempts < 5; attempts++ {
		code, err := shortcode.GenerateRandomCode(7)
		if err != nil {
			return store.Link{}, fmt.Errorf("failed to generate code: %v", err)
		}
		link.Code = code
		if err := s.store.CreateLink(link); err == nil {
			return link, nil
		}
		if !errors.Is(err, store.ErrCodeTaken) {
			return store.Link{}, fmt.Errorf("failed to create link: %v", err)
		}
	}
	return store.Link{}, errors.New("failed to generate a unique code")
}
