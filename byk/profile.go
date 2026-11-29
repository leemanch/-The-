package main

import (
	"bufio"
	"crypto/rand"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

const adminIdentity = "admin\x00admin"

func configureAdmin() error {
	sc := bufio.NewScanner(os.Stdin)
	if !sc.Scan() {
		return errors.New("передайте пароль через стандартный ввод")
	}
	secret := sc.Text()
	if !valid(secret, 30) || utf8.RuneCountInString(secret) < 3 {
		return errors.New("пароль должен содержать 3–30 символов")
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	hash, err := password(secret, salt)
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var uid int
	err = tx.QueryRow("SELECT id FROM users WHERE identity=?", adminIdentity).Scan(&uid)
	switch err {
	case sql.ErrNoRows:
		res, e := tx.Exec("INSERT INTO users(first,last,identity,salt,hash,created) VALUES('admin','admin',?,?,?,?)", adminIdentity, salt, hash, time.Now().Unix())
		if e != nil {
			return e
		}
		id, e := res.LastInsertId()
		if e != nil {
			return e
		}
		uid = int(id)
		if _, e = tx.Exec("INSERT INTO admins(uid) VALUES(?)", uid); e != nil {
			return e
		}
	case nil:
		var allowed bool
		if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM admins WHERE uid=?)", uid).Scan(&allowed); err != nil {
			return err
		}
		if !allowed {
			return errors.New("имя admin admin уже занимает обычный пользователь; обратитесь к владельцу базы")
		}
		if _, err = tx.Exec("UPDATE users SET salt=?,hash=? WHERE id=?", salt, hash, uid); err != nil {
			return err
		}
		if _, err = tx.Exec("DELETE FROM sessions WHERE uid=?", uid); err != nil {
			return err
		}
	default:
		return err
	}
	return tx.Commit()
}
func requireAdmin(id int) error {
	var ok bool
	if e := db.QueryRow("SELECT EXISTS(SELECT 1 FROM admins WHERE uid=?)", id).Scan(&ok); e != nil {
		return e
	}
	if !ok {
		return fail(403, "Требуются права администратора")
	}
	return nil
}
func dayStart(s string) (int64, error) {
	t, e := time.ParseInLocation("2006-01-02", s, time.FixedZone("MSK", 3*3600))
	if e != nil {
		return 0, fail(400, "Укажите дату по календарю")
	}
	return t.Unix(), nil
}
func adminEdit(w http.ResponseWriter, r *http.Request, id int, i input) error {
	if e := validateReview(i); e != nil {
		return e
	}
	ts, e := dayStart(i.Day)
	if e != nil {
		return e
	}
	// Preserve the original Moscow time within the newly selected day.
	return change("UPDATE dishes SET taste=?,looks=?,comment=?,rated=?+((rated+10800)%86400) WHERE id=? AND rated IS NOT NULL", i.Taste, i.Looks, strings.TrimSpace(i.Comment), ts, i.ID)
}
func adminDelete(w http.ResponseWriter, r *http.Request, id int, i input) error {
	return change("DELETE FROM dishes WHERE id=? AND rated IS NOT NULL", i.ID)
}

// The management screen targets ordinary accounts, including users without reviews.
const ordinaryUser = "NOT EXISTS (SELECT 1 FROM admins WHERE uid=users.id)"

func adminUsers(w http.ResponseWriter, r *http.Request) {
	id, err := userID(r)
	if err == nil {
		err = requireAdmin(id)
	}
	if err != nil {
		respond(w, nil, err)
		return
	}
	rows, err := db.Query("SELECT id,first,last FROM users WHERE " + ordinaryUser + " ORDER BY last,first,id")
	if err != nil {
		respond(w, nil, err)
		return
	}
	defer rows.Close()
	type account struct {
		ID          int
		First, Last string
	}
	users := []account{}
	for rows.Next() {
		var u account
		if err = rows.Scan(&u.ID, &u.First, &u.Last); err != nil {
			respond(w, nil, err)
			return
		}
		users = append(users, u)
	}
	respond(w, users, rows.Err())
}
func adminRenameUser(w http.ResponseWriter, r *http.Request, id int, i input) error {
	if !validName(i.First) || !validName(i.Last) {
		return fail(400, "Введите имя и фамилию длиной от 1 до 50 символов")
	}
	key := identity(i)
	if key == adminIdentity {
		return fail(409, "Это имя зарезервировано")
	}
	res, err := db.Exec("UPDATE OR IGNORE users SET first=?,last=?,identity=? WHERE id=? AND "+ordinaryUser, strings.TrimSpace(i.First), strings.TrimSpace(i.Last), key, i.ID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fail(409, "Имя уже занято или аккаунт недоступен. Обновите список.")
	}
	return nil
}
func adminDeleteUser(w http.ResponseWriter, r *http.Request, id int, i input) error {
	return change("DELETE FROM users WHERE id=? AND "+ordinaryUser, i.ID)
}
func authors(w http.ResponseWriter, r *http.Request) {
	rows, e := db.Query("SELECT id,first||' '||last FROM users WHERE EXISTS(SELECT 1 FROM dishes WHERE uid=users.id AND rated IS NOT NULL) ORDER BY last,first,id")
	if e != nil {
		respond(w, nil, e)
		return
	}
	defer rows.Close()
	type author struct {
		ID   int
		Name string
	}
	a := []author{}
	for rows.Next() {
		var v author
		if e = rows.Scan(&v.ID, &v.Name); e != nil {
			respond(w, nil, e)
			return
		}
		a = append(a, v)
	}
	respond(w, a, rows.Err())
}
func personal(w http.ResponseWriter, r *http.Request) {
	id, e := userID(r)
	if e != nil {
		respond(w, nil, e)
		return
	}
	var note string
	e = db.QueryRow("SELECT COALESCE((SELECT body FROM notes WHERE uid=?),'')", id).Scan(&note)
	if e != nil {
		respond(w, nil, e)
		return
	}
	rows, e := db.Query("SELECT id,name,comment FROM favorites WHERE uid=? ORDER BY id", id)
	if e != nil {
		respond(w, nil, e)
		return
	}
	defer rows.Close()
	type favorite struct {
		ID            int
		Name, Comment string
	}
	items := []favorite{}
	for rows.Next() {
		var v favorite
		if e = rows.Scan(&v.ID, &v.Name, &v.Comment); e != nil {
			respond(w, nil, e)
			return
		}
		items = append(items, v)
	}
	respond(w, map[string]any{"note": note, "favorites": items}, rows.Err())
}
func saveNote(w http.ResponseWriter, r *http.Request, id int, i input) error {
	if utf8.RuneCountInString(i.Comment) > 3000 {
		return fail(400, "До 3000 символов")
	}
	_, e := db.Exec("INSERT INTO notes(uid,body) VALUES(?,?) ON CONFLICT(uid) DO UPDATE SET body=excluded.body", id, strings.TrimSpace(i.Comment))
	return e
}
func saveFavorite(w http.ResponseWriter, r *http.Request, id int, i input) error {
	if utf8.RuneCountInString(i.Comment) > 1000 {
		return fail(400, "До 1000 символов")
	}
	res, e := db.Exec("INSERT INTO favorites(uid,name,comment) SELECT ?,name,? FROM catalog WHERE folded=? ON CONFLICT(uid,name) DO UPDATE SET comment=excluded.comment", id, strings.TrimSpace(i.Comment), fold(i.Name))
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if n == 0 {
		return fail(400, "Выберите блюдо из каталога")
	}
	return e
}
func removeFavorite(w http.ResponseWriter, r *http.Request, id int, i input) error {
	return change("DELETE FROM favorites WHERE id=? AND uid=?", i.ID, id)
}
