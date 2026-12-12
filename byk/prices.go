package main

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"strconv"
)

// Menu snapshot from https://klgkirov.thebull.ru/takeout/ on 2026-12-12.
//
//go:embed menu-prices.json
var menuSnapshot []byte

type menuPrice struct {
	Portion string `json:"portion,omitempty"`
	Kopecks int64  `json:"kopecks"`
}

var menuPrices = map[string][]menuPrice{}

func loadMenuPrices() error {
	var entries map[string][]menuPrice
	if err := json.Unmarshal(menuSnapshot, &entries); err != nil {
		return err
	}
	for name, prices := range entries {
		menuPrices[fold(name)] = prices
	}
	return nil
}

func singlePrice(name string) *int64 {
	options := menuPrices[fold(name)]
	if len(options) == 1 {
		return &options[0].Kopecks
	}
	return nil
}

// Keep recorded visit prices. Fill historical gaps only for unambiguous portions.
func backfillMenuPrices() error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec("INSERT OR IGNORE INTO seeds VALUES('menu-prices-20261212')")
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n > 0 {
		if _, err = tx.Exec("ALTER TABLE dishes ADD COLUMN estimated INTEGER NOT NULL DEFAULT 0"); err != nil {
			return err
		}
	}
	res, err = tx.Exec("INSERT OR IGNORE INTO seeds VALUES('menu-prices-20261212-corrections')")
	if err != nil {
		return err
	}
	n, err = res.RowsAffected()
	if err != nil || n == 0 {
		return err
	}
	rows, err := tx.Query("SELECT DISTINCT name FROM dishes WHERE price_kopecks IS NULL")
	if err != nil {
		return err
	}
	var names []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			rows.Close()
			return err
		}
		names = append(names, name)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	for _, name := range names {
		if price := singlePrice(name); price != nil {
			if _, err = tx.Exec("UPDATE dishes SET price_kopecks=?, estimated=1 WHERE name=? AND price_kopecks IS NULL", *price, name); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func dayTotal(w http.ResponseWriter, r *http.Request) {
	author, err := strconv.Atoi(r.URL.Query().Get("author"))
	if err != nil || author < 1 {
		respond(w, nil, fail(400, "Укажите автора"))
		return
	}
	start, err := dayStart(r.URL.Query().Get("day"))
	if err != nil {
		respond(w, nil, err)
		return
	}
	var total struct {
		Kopecks            *int64
		Missing, Estimated int
	}
	err = db.QueryRowContext(r.Context(), `SELECT SUM(price_kopecks), COUNT(*)-COUNT(price_kopecks), COALESCE(SUM(estimated),0)
		FROM dishes WHERE uid=? AND rated>=? AND rated<?`, author, start, start+86400).Scan(&total.Kopecks, &total.Missing, &total.Estimated)
	respond(w, total, err)
}
