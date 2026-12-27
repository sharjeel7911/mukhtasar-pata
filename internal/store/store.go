// Package store keeps links and their click history in memory.
package store

import (
	"errors"
	"sort"
	"sync"
	"time"
)

/*
	====================================================================================================
*/

// Error definitions
var (
	ErrNotFound  = errors.New("Link not found")
	ErrCodeTaken = errors.New("Short code is already in use")
)

/*
	====================================================================================================
*/

// Link represents a shortened URL with its metadata.
type Link struct {
	Code      string     `json:"code"`
	URL       string     `json:"url"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	Clicks    int        `json:"clicks"`
}

// HasExpired checks if the link has expired based on the current time.
func (l Link) HasExpired(now time.Time) bool {
	return l.ExpiresAt != nil && now.After(*l.ExpiresAt)
}

/*
	====================================================================================================
*/

// Click represents a single click event on a shortened URL, capturing relevant metadata.
type Click struct {
	Code     string    `json:"code"`
	At       time.Time `json:"at"`
	Referrer string    `json:"referrer"`
	Browser  string    `json:"browser"`
	Device   string    `json:"device"`
}

/*
	====================================================================================================
*/

// maxClicksPerLink caps the click history kept for one link
const maxClicksPerLink = 2000

// Store is an in-memory store for links and their click history, providing thread-safe operations.
type Store struct {
	mu     sync.RWMutex
	links  map[string]*Link
	clicks map[string][]Click
}

// New initializes and returns a new instance of Store with empty maps for links and clicks.
func NewStore() *Store {
	return &Store{
		links:  make(map[string]*Link),
		clicks: make(map[string][]Click),
	}
}

// CreateLink adds a new link to the store. It returns an error if the code is already taken.
func (s *Store) CreateLink(l Link) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.links[l.Code]; exists {
		return ErrCodeTaken
	}
	s.links[l.Code] = &l
	return nil
}

// DeleteLink removes a link and its associated click history from the store based on the provided code.
func (s *Store) DeleteLink(code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.links[code]; exists {
		delete(s.links, code)
		delete(s.clicks, code)
		return nil
	}
	return ErrNotFound
}

// GetLink retrieves a link from the store based on the provided code.
func (s *Store) GetLink(code string) (Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if link, exists := s.links[code]; exists {
		return *link, nil // return copy of link, not pointer (its dereferenced)
	}
	return Link{}, ErrNotFound
}

// ListLinks returns a slice of all links in the store, sorted by creation time in descending order.
func (s *Store) ListLinks() []Link {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Link, 0, len(s.links))
	for _, link := range s.links {
		if link != nil {
			out = append(out, *link)
		}
	}
	// map does not guarantee order, so we sort by `CreatedAt` descending using anonymous function
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

// AddClick records a click event for a specific link code. It increments the click count and maintains a capped history of clicks.
func (s *Store) AddClick(c Click) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if link, exists := s.links[c.Code]; exists {
		link.Clicks++                       // link is local variable, but it points to the same memory as the map value(because its a pointer), so we can modify it directly
		list := append(s.clicks[c.Code], c) // local slice to store `Click` structs
		if len(list) > maxClicksPerLink {
			list = list[len(list)-maxClicksPerLink:]
		}
		s.clicks[c.Code] = list // s.clicks stores { key:url, Val:slice of `Click` structs } -> map[string][]Click
	} else {
		return
	}
}

// GetClicks retrieves the click history for a specific link code, returning a copy of the slice to ensure thread safety.
func (s *Store) GetClicks(code string) []Click {
	s.mu.RLock()
	defer s.mu.RUnlock()

	clicks := s.clicks[code]
	result := make([]Click, len(clicks))
	copy(result, clicks)
	return result
}
