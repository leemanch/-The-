package main

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// Each query word can start anywhere in the name. A free start in the first
// DP row gives the minimum edit distance to a substring, not the whole name.
func substringCost(word, name string) int {
	if strings.Contains(name, word) {
		return 0
	}
	length := utf8.RuneCountInString(word)
	if length < 4 {
		return -1
	}
	limit := 1
	if length >= 8 {
		limit = 2
	}
	pattern := []rune(word)
	row := make([]int, len(pattern)+1)
	for i := range row {
		row[i] = i
	}
	best := len(pattern)
	for _, letter := range name {
		diagonal := 0
		for i, w := range pattern {
			previous := row[i+1]
			penalty := 0
			if w != letter {
				penalty = 1
			}
			row[i+1] = min(previous+1, row[i]+1, diagonal+penalty)
			diagonal = previous
		}
		best = min(best, row[len(pattern)])
	}
	if best > limit {
		return -1
	}
	return best
}
func searchCatalog(query string) ([]string, error) {
	rows, err := db.Query("SELECT name,folded FROM catalog ORDER BY folded")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type match struct {
		name  string
		score int
	}
	matches := []match{}
	words := strings.Fields(query)
	for rows.Next() {
		var name, key string
		if err = rows.Scan(&name, &key); err != nil {
			return nil, err
		}
		searchable := key
		if strings.Contains(" "+key+" ", " батат ") {
			searchable += " бататос"
		}
		score := 2
		if key == query {
			score = 0
		} else if strings.HasPrefix(key, query) {
			score = 1
		}
		for _, word := range words {
			cost := substringCost(word, searchable)
			if cost < 0 {
				score = -1
				break
			}
			score += cost * 10
		}
		if score >= 0 {
			matches = append(matches, match{name, score})
		}
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score < matches[j].score })
	names := make([]string, min(12, len(matches)))
	for i := range names {
		names[i] = matches[i].name
	}
	return names, nil
}

func migratePrice() error {
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	result, e := tx.Exec("INSERT OR IGNORE INTO seeds VALUES('dish-price-kopecks-v1')")
	if e != nil {
		return e
	}
	count, e := result.RowsAffected()
	if e != nil {
		return e
	}
	if count > 0 {
		if _, e = tx.Exec("ALTER TABLE dishes ADD COLUMN price_kopecks INTEGER CHECK(price_kopecks BETWEEN 0 AND 99999999)"); e != nil {
			return e
		}
	}
	return tx.Commit()
}
