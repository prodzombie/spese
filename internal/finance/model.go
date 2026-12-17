// Package finance describes the read-only, normalized Firefly data used by Spese.
package finance

type Transaction struct {
	ID            string `json:"id"`
	GroupID       string `json:"groupId"`
	Date          string `json:"date"`
	Kind          string `json:"kind"`
	Description   string `json:"description"`
	SourceID      string `json:"sourceId"`
	Source        string `json:"source"`
	DestinationID string `json:"destinationId"`
	Destination   string `json:"destination"`
	CategoryID    string `json:"categoryId"`
	Currency      string `json:"currency"`
	Cents         int64  `json:"cents"`
}

type Account struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Cents     int64  `json:"cents"`
	Currency  string `json:"currency"`
	Liability bool   `json:"liability"`
}
