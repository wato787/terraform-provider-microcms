// Package client implements the microCMS management API for schema operations.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

type Client struct {
	serviceID string
	baseURL   string
	key       string
	http      *http.Client
}

var serviceLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
var keyPattern = regexp.MustCompile(`^[!-~]+$`)

func (c *Client) ServiceID() string { return c.serviceID }

func ValidServiceID(s string) bool { return serviceLabel.MatchString(s) }
func ValidKey(s string) bool       { return keyPattern.MatchString(s) }

var defaultHTTPClient = &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func New(serviceID, key string) (*Client, error) {
	if !ValidServiceID(serviceID) || !ValidKey(key) {
		return nil, errors.New("invalid microCMS service ID or API key")
	}
	return &Client{
		serviceID: serviceID,
		baseURL:   "https://" + serviceID + ".microcms-management.io/api/v1/apis",
		key:       key,
		http:      defaultHTTPClient,
	}, nil
}

// HTTPError deliberately excludes response bodies and headers from diagnostics.
type HTTPError struct {
	StatusCode int
	Method     string
	RetryAfter string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("microCMS %s: HTTP %d %s", e.Method, e.StatusCode, http.StatusText(e.StatusCode))
}

func (c *Client) request(ctx context.Context, method, suffix string, in, out any) error {
	// Writes cannot be safely replayed after an ambiguous result.
	for attempt := 0; ; attempt++ {
		err := c.requestOnce(ctx, method, suffix, in, out)
		var status *HTTPError
		if method != http.MethodGet || attempt >= 2 || !errors.As(err, &status) || status.StatusCode != http.StatusTooManyRequests {
			return err
		}
		delay := retryDelay(status.RetryAfter, attempt, time.Now())
		if delay > 10*time.Second {
			return err
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func retryDelay(header string, attempt int, now time.Time) time.Duration {
	if seconds, err := strconv.ParseUint(header, 10, 32); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if deadline, err := http.ParseTime(header); err == nil && deadline.After(now) {
		return deadline.Sub(now)
	}
	return time.Second << attempt
}

func (c *Client) requestOnce(ctx context.Context, method, suffix string, in, out any) error {
	var body bytes.Buffer
	if in != nil {
		if err := json.NewEncoder(&body).Encode(in); err != nil {
			return errors.New("invalid microCMS request JSON")
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+suffix, &body)
	if err != nil {
		return err
	}
	req.Header.Set("X-MICROCMS-API-KEY", c.key)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return context.DeadlineExceeded
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("microCMS %s: transport failure", method)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &HTTPError{resp.StatusCode, method, resp.Header.Get("Retry-After")}
	}
	const limit = 16 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return fmt.Errorf("microCMS %s: cannot read response", method)
	}
	if len(data) > limit {
		return errors.New("microCMS response exceeds 16 MiB")
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("microCMS %s: invalid response JSON", method)
	}
	return nil
}
