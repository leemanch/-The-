package main

import (
	"context"
	"database/sql"
	"net/http"
)

type visitDish struct {
	Name, Comment string
	Taste, Looks  int
	PriceKopecks  *int64
}

type visitParticipant struct {
	ID                 int
	Name               string
	TotalKopecks       int64
	Missing, Estimated int
	Dishes             []visitDish
}

func recentVisitDays(ctx context.Context, tx *sql.Tx) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT date(rated,'unixepoch','+3 hours') AS day
		FROM dishes WHERE rated IS NOT NULL ORDER BY day DESC LIMIT 3`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	days := []string{}
	for rows.Next() {
		var day string
		if err := rows.Scan(&day); err != nil {
			return nil, err
		}
		days = append(days, day)
	}
	return days, rows.Err()
}

func visitParticipants(ctx context.Context, tx *sql.Tx, day string) ([]visitParticipant, error) {
	start, err := dayStart(day)
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT u.id,u.last||' '||u.first,d.name,d.comment,d.taste,d.looks,d.price_kopecks,d.estimated
		FROM dishes d JOIN users u ON u.id=d.uid WHERE d.rated>=? AND d.rated<?
		ORDER BY u.last,u.first,u.id,d.rated,d.id`, start, start+86400)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	people := []visitParticipant{}
	for rows.Next() {
		var id, estimated int
		var name string
		var dish visitDish
		if err := rows.Scan(&id, &name, &dish.Name, &dish.Comment, &dish.Taste, &dish.Looks, &dish.PriceKopecks, &estimated); err != nil {
			return nil, err
		}
		if len(people) == 0 || people[len(people)-1].ID != id {
			people = append(people, visitParticipant{ID: id, Name: name})
		}
		person := &people[len(people)-1]
		dish.Comment = normalizeComment(dish.Comment)
		person.Dishes = append(person.Dishes, dish)
		if dish.PriceKopecks == nil {
			person.Missing++
		} else {
			person.TotalKopecks += *dish.PriceKopecks
		}
		person.Estimated += estimated
	}
	return people, rows.Err()
}

func publicDay(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		respond(w, nil, err)
		return
	}
	defer tx.Rollback()
	recent, err := recentVisitDays(ctx, tx)
	if err != nil {
		respond(w, nil, err)
		return
	}
	day := r.URL.Query().Get("day")
	if day == "" && len(recent) > 0 {
		day = recent[0]
	}
	people := []visitParticipant{}
	if day != "" {
		people, err = visitParticipants(ctx, tx, day)
		if err != nil {
			respond(w, nil, err)
			return
		}
	}
	if err = tx.Commit(); err != nil {
		respond(w, nil, err)
		return
	}
	respond(w, map[string]any{"recent": recent, "day": day, "people": people}, nil)
}

// Profile date headers show the complete daily amount even when reviews span pages.
func personalDayTotals(w http.ResponseWriter, r *http.Request) {
	id, err := userID(r)
	if err != nil {
		respond(w, nil, err)
		return
	}
	rows, err := db.QueryContext(r.Context(), `SELECT date(rated,'unixepoch','+3 hours'), SUM(price_kopecks), COUNT(*)-COUNT(price_kopecks)
		FROM dishes WHERE uid=? AND rated IS NOT NULL GROUP BY 1`, id)
	if err != nil {
		respond(w, nil, err)
		return
	}
	defer rows.Close()
	type total struct {
		Kopecks *int64
		Missing int
	}
	result := map[string]total{}
	for rows.Next() {
		var day string
		var sum total
		if err = rows.Scan(&day, &sum.Kopecks, &sum.Missing); err != nil {
			respond(w, nil, err)
			return
		}
		result[day] = sum
	}
	respond(w, result, rows.Err())
}
