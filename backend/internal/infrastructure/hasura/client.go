// Package hasura is the persistence adapter: it talks to Hasura over GraphQL and
// translates rows and failures into domain types and errors. All operations go through Client.query, which
// uses the admin secret and checks HTTP and GraphQL errors.
//
// Filters and inserts are passed as *_bool_exp / *_insert_input / *_set_input
// variables so Hasura coerces values to the real column types.
package hasura

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// Client is a Hasura GraphQL client authenticated with the admin secret.
type Client struct {
	endpoint    string
	adminSecret string
	http        *http.Client
}

func New(endpoint, adminSecret string) *Client {
	return &Client{
		endpoint:    endpoint,
		adminSecret: adminSecret,
		http:        &http.Client{Timeout: 15 * time.Second},
	}
}

// Ping checks that Hasura is reachable and accepts our admin secret.
func (c *Client) Ping(ctx context.Context) error {
	return c.query(ctx, "query { __typename }", nil, nil)
}

func (c *Client) query(ctx context.Context, query string, variables map[string]interface{}, out interface{}) error {
	body, err := json.Marshal(map[string]interface{}{"query": query, "variables": variables})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-hasura-admin-secret", c.adminSecret)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var envelope struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return fmt.Errorf("decoding hasura response (status %d): %w", resp.StatusCode, err)
	}
	if len(envelope.Errors) > 0 {
		return fmt.Errorf("hasura: %s", envelope.Errors[0].Message)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("hasura returned status %d", resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(envelope.Data, out)
}

func eq(field string, value interface{}) map[string]interface{} {
	return map[string]interface{}{field: map[string]interface{}{"_eq": value}}
}

func and(conds ...map[string]interface{}) map[string]interface{} {
	list := make([]interface{}, len(conds))
	for i, c := range conds {
		list[i] = c
	}
	return map[string]interface{}{"_and": list}
}

// flexString decodes a JSON string or number (Hasura returns numeric/bigint columns
// as either depending on configuration).
type flexString string

func (f *flexString) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*f = ""
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*f = flexString(s)
		return nil
	}
	*f = flexString(b)
	return nil
}

func (f flexString) int() int {
	n, _ := strconv.Atoi(string(f))
	return n
}
