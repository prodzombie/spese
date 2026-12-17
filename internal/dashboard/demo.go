package dashboard

import (
	"context"
	"fmt"
	"time"

	"spese/internal/finance"
)

// Demo generates the same journals for a given calendar month on every read.
type Demo struct{ Today time.Time }

func (Demo) Categories(context.Context) (map[string]string, error) {
	return map[string]string{
		"1": "Casa", "2": "Alimentari", "3": "Ristoranti", "4": "Trasporti",
		"5": "Tempo libero", "6": "Salute", "7": "Shopping", "8": "Stipendio", "9": "Utenze",
	}, nil
}

func (d Demo) start() time.Time {
	return time.Date(d.Today.Year(), d.Today.Month()-11, 1, 0, 0, 0, 0, d.Today.Location())
}

type example struct {
	day                             int
	category, merchant, description string
	amount                          int64
}

func (d Demo) Transactions(_ context.Context, m time.Time) ([]finance.Transaction, error) {
	if m.Before(d.start()) || m.After(d.Today) {
		return nil, nil
	}
	examples := []example{
		{1, "8", "Studio Nord", "Stipendio", 286000},
		{2, "1", "Casa", "Affitto", 72000},
		{2, "2", "Coop", "Spesa settimanale", 7820},
		{3, "4", "ATM", "Abbonamento mensile", 3900},
		{4, "3", "Osteria del Porto", "Cena", 4800},
		{5, "9", "Fibra", "Internet", 2990},
		{5, "5", "Cinema Centrale", "Due biglietti", 1600},
		{6, "", "Risparmi", "Giroconto", 30000},
		{6, "2", "Panificio Oliva", "Pane e focaccia", 850},
		{7, "7", "Libreria Aurora", "Libri", 3290},
		{8, "6", "Farmacia San Marco", "Farmaci", 2140},
		{9, "3", "Bar Giardino", "Pranzo", 1850},
		{9, "2", "Esselunga", "Spesa settimanale", 9650},
		{10, "4", "Trenitalia", "Biglietti treno", 3500},
		{11, "3", "Pizzeria Roma", "Pizza", 3400},
		{12, "5", "Teatro Comunale", "Concerto", 5200},
		{13, "9", "Energia", "Bolletta luce", 6825},
		{14, "2", "Mercato", "Frutta e verdura", 2890},
		{14, "", "Pagamenti POS", "Pagamento con carta", 1850},
		{15, "3", "Osteria del Porto", "Cena tra amici", 7400},
		{16, "7", "Casa Verde", "Piante", 2900},
		{16, "2", "Coop", "Spesa settimanale", 6560},
		{17, "4", "Stazione di servizio", "Carburante", 4900},
		{18, "3", "Bar Giardino", "Pranzo", 1500},
		{19, "5", "Palestra", "Quota mensile", 4800},
		{20, "6", "Centro medico", "Visita", 6500},
		{21, "2", "Mercato", "Spesa al mercato", 3600},
		{22, "", "Pagamenti POS", "Pagamento con carta", 1240},
		{23, "2", "Coop", "Spesa settimanale", 6520},
		{24, "4", "Trenitalia", "Viaggio", 3650},
		{25, "3", "Pizzeria Roma", "Cena", 4100},
		{26, "1", "Condominio", "Spese condominiali", 11100},
		{27, "7", "Articoli sportivi", "Sport", 5770},
		{28, "2", "Esselunga", "Spesa settimanale", 7800},
	}
	var rows []finance.Transaction
	n := int64(m.Year()*12 + int(m.Month()))
	for i, e := range examples {
		id := fmt.Sprintf("%s%02d", m.Format("200601"), i)
		tx := finance.Transaction{ID: id, GroupID: id, Date: m.AddDate(0, 0, e.day-1).Format(time.DateOnly), Currency: "EUR",
			CategoryID: e.category, Kind: "withdrawal", Description: e.description, Cents: e.amount,
			SourceID: "bank", Source: "Conto corrente", DestinationID: "shop-" + e.merchant, Destination: e.merchant}
		switch {
		case e.category == "8":
			tx.Kind = "deposit"
			tx.SourceID, tx.Source, tx.DestinationID, tx.Destination = tx.DestinationID, e.merchant, "bank", "Conto corrente"
		case e.description == "Giroconto":
			tx.Kind = "transfer"
			tx.DestinationID = "savings"
		case e.category != "1" && e.category != "9":
			tx.Cents = tx.Cents * (70 + (n*17+int64(i)*13)%61) / 100
			if e.category == "3" && m.Month()%3 == 0 {
				tx.Cents += 1950
			}
			if i%2 == 0 {
				tx.SourceID, tx.Source = "card", "Carta di credito"
			}
		}
		rows = append(rows, tx)
	}
	return rows, nil
}

func (d Demo) Accounts(ctx context.Context, date time.Time) ([]finance.Account, error) {
	if date.Before(d.start().AddDate(0, 0, -1)) {
		return nil, nil
	}
	balances := map[string]int64{"bank": 380000, "savings": 960000, "card": -32100}
	for m := d.start(); !m.After(date); m = m.AddDate(0, 1, 0) {
		rows, _ := d.Transactions(ctx, m)
		for _, r := range rows {
			if r.Date > date.Format(time.DateOnly) {
				continue
			}
			balances[r.SourceID] -= r.Cents
			balances[r.DestinationID] += r.Cents
		}
	}
	return []finance.Account{
		{ID: "bank", Name: "Conto corrente", Cents: balances["bank"], Currency: "EUR"},
		{ID: "savings", Name: "Risparmi", Cents: balances["savings"], Currency: "EUR"},
		{ID: "card", Name: "Carta di credito", Cents: balances["card"], Currency: "EUR", Liability: true},
	}, nil
}
