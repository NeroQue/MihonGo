// Package engine speaks to a Mihon extension engine over its GraphQL API.
// The engine runs the real extension APKs, because Go cannot load Android
// bytecode. See internal/engine/README.md for the contract.
package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// maxBody caps one reply. A source can return a large page of manga, but a
// reply above this size is a fault, not data.
const maxBody = 4 << 20

// Client is one engine. Base is the server root, such as
// http://127.0.0.1:4567. HTTP is optional.
type Client struct {
	Base *url.URL
	HTTP *http.Client
}

// New checks the address and returns a client. A bare host, a file path or a
// missing scheme fails here, before any request.
func New(raw string, hc *http.Client) (*Client, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, fmt.Errorf("engine: bad address: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("engine: address must use http or https")
	}
	if u.Host == "" {
		return nil, fmt.Errorf("engine: address has no host")
	}
	if u.User != nil {
		return nil, fmt.Errorf("engine: address must not carry a user")
	}
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	u.Path = strings.TrimRight(u.Path, "/")
	return &Client{Base: u, HTTP: hc}, nil
}

// Endpoint is the GraphQL address. Every call goes here.
func (c *Client) Endpoint() string {
	u := *c.Base
	u.Path = strings.TrimRight(u.Path, "/") + "/api/graphql"
	return u.String()
}

type request struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

type reply struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// do sends one GraphQL document and fills out from the data field. A GraphQL
// error is an error even when the HTTP status is 200, because the engine
// reports a failed source call that way.
func (c *Client) do(ctx context.Context, query string, vars map[string]any, out any) error {
	body, err := json.Marshal(request{Query: query, Variables: vars})
	if err != nil {
		return fmt.Errorf("engine: encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint(), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("engine: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("engine: call: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return fmt.Errorf("engine: read reply: %w", err)
	}
	if len(data) > maxBody {
		return fmt.Errorf("engine: reply is larger than %d bytes", maxBody)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("engine: HTTP %d: %s", resp.StatusCode, firstLine(data))
	}
	var r reply
	if err := json.Unmarshal(data, &r); err != nil {
		return fmt.Errorf("engine: decode reply: %w", err)
	}
	if len(r.Errors) > 0 {
		msgs := make([]string, 0, len(r.Errors))
		for _, e := range r.Errors {
			msgs = append(msgs, strings.TrimSpace(e.Message))
		}
		return fmt.Errorf("engine: %s", strings.Join(msgs, "; "))
	}
	if len(r.Data) == 0 {
		return fmt.Errorf("engine: reply has no data")
	}
	if err := json.Unmarshal(r.Data, out); err != nil {
		return fmt.Errorf("engine: decode data: %w", err)
	}
	return nil
}

func firstLine(data []byte) string {
	s := strings.TrimSpace(string(data))
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 120 {
		s = s[:120]
	}
	return s
}
