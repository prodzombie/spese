// Package firefly reads Firefly III's v1 REST API.
package firefly

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"spese/internal/finance"
)

type Client struct {
	base, token string
	location    *time.Location
	http        *http.Client
}

func New(base, token string, location *time.Location) (*Client, error) {
	_, err := url.ParseRequestURI(base)
	if err != nil {
		return nil, err
	}
	return &Client{base: strings.TrimRight(base, "/") + "/api/v1/", token: token, location: location, http: &http.Client{Timeout: 10 * time.Second}}, nil
}

type resource[T any] struct {
	ID         string `json:"id"`
	Attributes T      `json:"attributes"`
}

type page[T any] struct {
	Data []resource[T] `json:"data"`
	Meta struct {
		Pagination struct {
			Current int `json:"current_page"`
			Total   int `json:"total_pages"`
		} `json:"pagination"`
	} `json:"meta"`
}

func readAll[T any](ctx context.Context, c *Client, path string, q url.Values) ([]resource[T], error) {
	var rows []resource[T]
	for n := 1; ; n++ {
		q.Set("page", strconv.Itoa(n))
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path+"?"+q.Encode(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Authorization", "Bearer "+c.token)
		res, err := c.http.Do(req)
		if err != nil {
			return nil, err
		}
		var p page[T]
		err = json.NewDecoder(res.Body).Decode(&p)
		res.Body.Close()
		if err != nil {
			return nil, err
		}
		rows = append(rows, p.Data...)
		if n >= p.Meta.Pagination.Total {
			return rows, nil
		}
	}
}

type journal struct {
	ID            string    `json:"transaction_journal_id"`
	Type          string    `json:"type"`
	Date          time.Time `json:"date"`
	Description   string    `json:"description"`
	SourceID      string    `json:"source_id"`
	Source        string    `json:"source_name"`
	DestinationID string    `json:"destination_id"`
	Destination   string    `json:"destination_name"`
	CategoryID    string    `json:"category_id"`
	Currency      string    `json:"currency_code"`
	Amount        string    `json:"amount"`
}

type group struct {
	Transactions []journal `json:"transactions"`
}

func (c *Client) Transactions(ctx context.Context, month time.Time) ([]finance.Transaction, error) {
	q := url.Values{"start": {month.Format(time.DateOnly)}, "end": {month.AddDate(0, 1, -1).Format(time.DateOnly)}}
	groups, err := readAll[group](ctx, c, "transactions", q)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	var rows []finance.Transaction
	for _, g := range groups {
		for _, j := range g.Attributes.Transactions {
			if seen[j.ID] {
				continue
			}
			seen[j.ID] = true
			value, err := cents(j.Amount)
			if err != nil {
				return nil, fmt.Errorf("transaction: %w", err)
			}
			rows = append(rows, finance.Transaction{
				ID: j.ID, GroupID: g.ID, Kind: j.Type, Date: j.Date.In(c.location).Format(time.DateOnly),
				SourceID: j.SourceID, Source: j.Source, DestinationID: j.DestinationID, Destination: j.Destination,
				CategoryID: j.CategoryID, Description: j.Description, Currency: j.Currency, Cents: value,
			})
		}
	}
	return rows, nil
}
