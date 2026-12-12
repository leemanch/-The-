package main

import (
	"net/http"
	"strings"
	"unicode/utf8"
)

// Zero identifies the original single note. Read it directly so that older
// clients and existing installations keep using the same record.
func listNotes(w http.ResponseWriter, r *http.Request) {
	uid, e := userID(r)
	if e != nil {
		respond(w, nil, e)
		return
	}
	rows, e := db.Query("SELECT 0 AS id,body FROM notes WHERE uid=? AND body<>'' UNION ALL SELECT id,body FROM extra_notes WHERE uid=? ORDER BY id DESC", uid, uid)
	if e != nil {
		respond(w, nil, e)
		return
	}
	defer rows.Close()
	type note struct {
		ID   int
		Body string
	}
	notes := []note{}
	for rows.Next() {
		var n note
		if e = rows.Scan(&n.ID, &n.Body); e != nil {
			respond(w, nil, e)
			return
		}
		notes = append(notes, n)
	}
	respond(w, notes, rows.Err())
}
func noteText(i input) (string, error) {
	s := strings.TrimSpace(i.Comment)
	if s == "" || utf8.RuneCountInString(s) > 3000 {
		return "", fail(400, "Введите от 1 до 3000 символов")
	}
	return s, nil
}
func createNote(w http.ResponseWriter, r *http.Request, uid int, i input) error {
	body, e := noteText(i)
	if e != nil {
		return e
	}
	_, e = db.Exec("INSERT INTO extra_notes(uid,body) VALUES(?,?)", uid, body)
	return e
}
func editNote(w http.ResponseWriter, r *http.Request, uid int, i input) error {
	body, e := noteText(i)
	if e != nil {
		return e
	}
	if i.ID == 0 {
		return change("UPDATE notes SET body=? WHERE uid=?", body, uid)
	}
	return change("UPDATE extra_notes SET body=? WHERE uid=? AND id=?", body, uid, i.ID)
}
func deleteNote(w http.ResponseWriter, r *http.Request, uid int, i input) error {
	if i.ID == 0 {
		return change("DELETE FROM notes WHERE uid=?", uid)
	}
	return change("DELETE FROM extra_notes WHERE uid=? AND id=?", uid, i.ID)
}
