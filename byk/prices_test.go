package main

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestHistoricalDayTotal(t *testing.T) {
	testDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	old := db
	db = testDB
	t.Cleanup(func() { db.Close(); db = old })
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	for _, step := range []func() error{seedCatalog, migratePrice, loadMenuPrices} {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
	start, err := dayStart("2026-12-12")
	if err != nil {
		t.Fatal(err)
	}
	insert := func(author int, name string, when, price any) {
		t.Helper()
		if _, err := db.Exec("INSERT INTO dishes(uid,name,rated,price_kopecks) VALUES(?,?,?,?)", author, name, when, price); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 31; i++ {
		insert(1, "Тёплый салат с цыпленком", start, nil)
	}
	insert(1, "Картофель Батат фри", start+86399, 12345)
	insert(1, "Bruni Prosecco Brut", start, nil) // Two portions, historical choice unknown.
	insert(1, "Другое", start, nil)
	insert(1, "Подарок", start, 0)
	insert(1, "Картофель Батат фри", start-1, nil)
	insert(1, "Картофель Батат фри", start+86400, nil)
	insert(1, "Картофель Батат фри", nil, nil)
	insert(2, "Картофель Батат фри", start, nil)
	for i := 0; i < 2; i++ {
		if err := backfillMenuPrices(); err != nil {
			t.Fatal(err)
		}
	}
	response := httptest.NewRecorder()
	dayTotal(response, httptest.NewRequest("GET", "/api/day-total?day=2026-12-12&author=1", nil))
	var result struct {
		Kopecks            int64
		Missing, Estimated int
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if response.Code != 200 || result.Kopecks != 31*40000+12345 || result.Missing != 2 || result.Estimated != 31 {
		t.Fatalf("unexpected day total (%d): %+v", response.Code, result)
	}
	t.Run("previously migrated database receives corrected menu prices", func(t *testing.T) {
		if _, err := db.Exec("DELETE FROM seeds WHERE name='menu-prices-20261212-corrections'"); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{
			"Соус брусничный с розмарином", "Бабл Ти Вишня-Миндаль Cheese", "Бабл Ти Манго-Маракуйя Cheese",
			"Картофельная запеканка с грибами и брискетом", "Alasani Valley Askaneli 2024", "Cellar Selection Chardonnay, 2023",
		} {
			insert(3, name, start, nil)
		}
		insert(3, "Бабл Ти Вишня-Миндаль Cheese", start, 37500)
		if err := backfillMenuPrices(); err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		dayTotal(response, httptest.NewRequest("GET", "/api/day-total?day=2026-12-12&author=3", nil))
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Kopecks != 7000+39000+39000+37500 || result.Missing != 3 || result.Estimated != 3 {
			t.Fatalf("unexpected corrected prices: %+v", result)
		}
	})
}
