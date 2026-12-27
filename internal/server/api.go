package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/sharjeel7911/mukhtasar-pata/internal/shortcode"
	"github.com/sharjeel7911/mukhtasar-pata/internal/store"
)

// linkResponse represents the structure of the response payload for a shortened link.
type linkResponse struct {
	store.Link
	ShortURL string `json:"short_url"`
}

/*
viewLinkResponse constructs a linkResponse object from a store.Link, including the full shortened URL.
if the base URL is "http://localhost:8080" and the link code is "abc123",
the ShortURL will be "http://localhost:8080/abc123".
OR for mukhtasar, if the base URL is "https://mukhtasar.com" and the link code is "xyz789",
the ShortURL will be "https://mukhtasar.com/xyz789".
*/
func (s *Server) viewLinkResponse(link store.Link) linkResponse {
	return linkResponse{
		Link:     link,
		ShortURL: s.config.BaseURL + "/" + link.Code,
	}
}

// handleHealth is an HTTP handler that responds with a simple health check status.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

/*
apiCreate handles the API endpoint for creating a new shortened link.
It validates the request, creates the link, and responds with the appropriate status and data.
*/
func (s *Server) apiCreate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // Limit request body to 1MB
	var req createRequest
	// Decode the JSON request body into the createRequest struct. If decoding fails, respond with a 400 Bad Request.
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "body must be a valid JSON")
		return
	}

	link, err := s.createLink(req)
	if err != nil {
		s.writeCreateError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, s.viewLinkResponse(link))
}

// writeCreateError is a helper function that writes an appropriate HTTP error response based on the type of error.
func (s *Server) writeCreateError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrCodeTaken):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrInvalidURL), errors.Is(err, ErrInvalidExpiry), errors.Is(err, shortcode.ErrInvalidAlias), errors.Is(err, shortcode.ErrReservedAlias):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		s.logger.Error("createLink failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

// apiList handles the API endpoint for listing all shortened links in our store.
func (s *Server) apiList(w http.ResponseWriter, r *http.Request) {
	links := s.store.ListLinks()
	out := make([]linkResponse, 0, len(links))
	for _, link := range links {
		out = append(out, s.viewLinkResponse(link))
	}
	writeJSON(w, http.StatusOK, out)
}

// apiGet handles the API endpoint for retrieving a specific shortened link based on its code.
func (s *Server) apiGet(w http.ResponseWriter, r *http.Request) {
	link, err := s.store.GetLink(r.PathValue("code"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.viewLinkResponse(link))
}

// apiDelete handles the API endpoint for deleting a specific shortened link based on its code.
func (s *Server) apiDelete(w http.ResponseWriter, r *http.Request) {
	err := s.store.DeleteLink(r.PathValue("code"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
