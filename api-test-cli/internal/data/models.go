package data

import (
	"net/http"

	"github.com/google/uuid"
)

// RequestItem represents a single API request configuration.
type RequestItem struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	Query   map[string]string `json:"query,omitempty"`
	Body    string            `json:"body,omitempty"`
	Auth    *Auth             `json:"auth,omitempty"`
}

// Response holds the results from an API call, designed for persistence.
type Response struct {
	Status      string      `json:"status"`
	StatusCode  int         `json:"status_code"`
	Headers     http.Header `json:"headers"`
	Body        []byte      `json:"body"`
	RequestSent http.Header `json:"request_sent"` // Storing sent request headers
}

// NewRequestItem creates a blank request item with default values.
func NewRequestItem() *RequestItem {
	return &RequestItem{
		ID:     uuid.NewString(),
		Name:   "New Request",
		Method: "GET",
		URL:    "https://",
		Headers: map[string]string{
			"Accept":       "application/json",
			"Content-Type": "application/json",
			"User-Agent":   "apitool/0.2",
		},
		Body: "{}",
	}
}

// Auth represents authorization details for a request.
type Auth struct {
	Type  string `json:"type"` // "basic" or "bearer"
	User  string `json:"user,omitempty"`
	Pass  string `json:"pass,omitempty"`
	Token string `json:"token,omitempty"`
}

// Collection holds a group of request items.
type Collection struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Items []*RequestItem `json:"items"`
}

// AppData is the top-level structure for all persisted data.
type AppData struct {
	Collections []*Collection       `json:"collections"`
	History     []*RequestItem      `json:"history"`
	Cache       map[string]Response `json:"cache,omitempty"` // NEW: For caching responses
}
