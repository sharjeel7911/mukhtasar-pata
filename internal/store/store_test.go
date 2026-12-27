package store

import (
	"errors"
	"testing"
	"time"
)

func TestCreateAndGetLink(t *testing.T) {
	s := NewStore()
	link := Link{Code: "abc", URL: "https://example.com"}

	// 1. Create a link
	if err := s.CreateLink(link); err != nil {
		t.Fatalf("CreateLink failed: %v", err)
	}

	// 2. Creating the same code again should return ErrCodeTaken
	if err := s.CreateLink(link); !errors.Is(err, ErrCodeTaken) {
		t.Errorf("expected ErrCodeTaken, got %v", err)
	}

	// 3. Get the link back
	got, err := s.GetLink("abc")
	if err != nil {
		t.Fatalf("GetLink failed: %v", err)
	}
	if got.URL != "https://example.com" {
		t.Errorf("got URL %q, want %q", got.URL, "https://example.com")
	}

	// 4. Getting a missing link should return ErrNotFound
	if _, err := s.GetLink("missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestDeleteLink(t *testing.T) {
	s := NewStore()
	_ = s.CreateLink(Link{Code: "abc", URL: "https://example.com"})

	// Delete existing link
	if err := s.DeleteLink("abc"); err != nil {
		t.Fatalf("DeleteLink failed: %v", err)
	}

	// Deleting again should return ErrNotFound
	if err := s.DeleteLink("abc"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestListLinks(t *testing.T) {
	s := NewStore()
	now := time.Now()

	_ = s.CreateLink(Link{Code: "old", CreatedAt: now.Add(-time.Hour)})
	_ = s.CreateLink(Link{Code: "new", CreatedAt: now})

	links := s.ListLinks()
	if len(links) != 2 {
		t.Fatalf("got %d links, want 2", len(links))
	}
	if links[0].Code != "new" {
		t.Errorf("expected newest link first, got %q", links[0].Code)
	}
}

func TestAddAndGetClicks(t *testing.T) {
	s := NewStore()
	_ = s.CreateLink(Link{Code: "abc", URL: "https://example.com"})

	s.AddClick(Click{Code: "abc", Browser: "Chrome"})

	link, _ := s.GetLink("abc")
	if link.Clicks != 1 {
		t.Errorf("got %d clicks, want 1", link.Clicks)
	}

	clicks := s.GetClicks("abc")
	if len(clicks) != 1 || clicks[0].Browser != "Chrome" {
		t.Errorf("unexpected clicks: %+v", clicks)
	}
}

func TestHasExpired(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Minute)
	future := now.Add(time.Minute)

	if (Link{}).HasExpired(now) {
		t.Error("link with nil ExpiresAt should not be expired")
	}
	if !(Link{ExpiresAt: &past}).HasExpired(now) {
		t.Error("link with past ExpiresAt should be expired")
	}
	if (Link{ExpiresAt: &future}).HasExpired(now) {
		t.Error("link with future ExpiresAt should not be expired")
	}
}
