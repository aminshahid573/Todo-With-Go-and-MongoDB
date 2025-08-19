package api

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aminshahid573/api-test-cli/internal/data"
)

// ResponseData holds the results from an API call.
type ResponseData struct {
	Status      string
	StatusCode  int
	Headers     http.Header
	Body        []byte
	RequestSent *http.Request
}

// DoRequest performs the HTTP request based on the RequestItem.
func DoRequest(ctx context.Context, r *data.RequestItem) (data.Response, error) {
	var out data.Response
	method := strings.ToUpper(r.Method)
	if method == "" {
		method = "GET"
	}

	finalURL, err := buildURL(r.URL, r.Query)
	if err != nil {
		return out, err
	}

	var body io.Reader
	if r.Body != "" {
		body = bytes.NewBufferString(r.Body)
	}

	req, err := http.NewRequestWithContext(ctx, method, finalURL, body)
	if err != nil {
		return out, err
	}

	// Set headers
	for k, v := range r.Headers {
		req.Header.Set(k, v)
	}

	// Handle auth
	if r.Auth != nil {
		if r.Auth.Type == "basic" {
			req.SetBasicAuth(r.Auth.User, r.Auth.Pass)
		} else if r.Auth.Type == "bearer" && r.Auth.Token != "" {
			req.Header.Set("Authorization", "Bearer "+r.Auth.Token)
		}
	}

	out.RequestSent = req.Header

	// Make the request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return out, err
	}

	out.Status = resp.Status
	out.StatusCode = resp.StatusCode
	out.Headers = resp.Header
	out.Body = b

	return out, nil
}

func buildURL(raw string, q map[string]string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	qv := u.Query()
	for k, v := range q {
		qv.Set(k, v)
	}
	u.RawQuery = qv.Encode()
	return u.String(), nil
}
