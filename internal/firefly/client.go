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
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("invalid FIREFLY_BASE_URL")
	}
	return &Client{
		base: strings.TrimRight(base, "/") + "/api/v1/", token: token, location: location,
		http: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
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
		if res.StatusCode != http.StatusOK {
			res.Body.Close()
			return nil, fmt.Errorf("firefly %s: HTTP %d", path, res.StatusCode)
		}
		var p page[T]
		err = json.NewDecoder(res.Body).Decode(&p)
		res.Body.Close()
		if err != nil {
			return nil, err
		}
		if p.Data == nil || p.Meta.Pagination.Current != n || p.Meta.Pagination.Total < n {
			return nil, fmt.Errorf("firefly %s: incomplete page", path)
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
		if g.ID == "" || len(g.Attributes.Transactions) == 0 {
			return nil, fmt.Errorf("firefly: incomplete group")
		}
		for _, j := range g.Attributes.Transactions {
			if j.ID == "" || j.Type == "" || j.Date.IsZero() || j.Currency == "" {
				return nil, fmt.Errorf("firefly: incomplete journal")
			}
			date := j.Date.In(c.location)
			if date.Year() != month.Year() || date.Month() != month.Month() || seen[j.ID] {
				continue
			}
			seen[j.ID] = true
			value, err := euroAmount(j.Currency, j.Amount)
			if err != nil {
				return nil, fmt.Errorf("transaction: %w", err)
			}
			rows = append(rows, finance.Transaction{
				ID: j.ID, GroupID: g.ID, Kind: j.Type, Date: date.Format(time.DateOnly),
				SourceID: j.SourceID, Source: j.Source, DestinationID: j.DestinationID, Destination: j.Destination,
				CategoryID: j.CategoryID, Description: j.Description, Currency: j.Currency, Cents: value,
			})
		}
	}
	return rows, nil
}

type account struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Currency string `json:"currency_code"`
	Balance  string `json:"current_balance"`
}

func (c *Client) Accounts(ctx context.Context, date time.Time) ([]finance.Account, error) {
	items, err := readAll[account](ctx, c, "accounts", url.Values{"date": {date.Format(time.DateOnly)}})
	if err != nil {
		return nil, err
	}
	var accounts []finance.Account
	for _, item := range items {
		a := item.Attributes
		if a.Type != "asset" && a.Type != "liability" && a.Type != "liabilities" {
			continue
		}
		value, err := euroAmount(a.Currency, a.Balance)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, finance.Account{ID: item.ID, Name: a.Name, Currency: a.Currency, Cents: value, Liability: a.Type != "asset"})
	}
	return accounts, nil
}

func (c *Client) Categories(ctx context.Context) (map[string]string, error) {
	items, err := readAll[struct {
		Name string `json:"name"`
	}](ctx, c, "categories", url.Values{})
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(items))
	for _, item := range items {
		names[item.ID] = item.Attributes.Name
	}
	return names, nil
}
