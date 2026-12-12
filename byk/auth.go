package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const lifetime = 30 * 24 * 3600

var hashSlots = make(chan struct{}, 2)

// Bound password guesses for the single privileged account across clients.
var adminAttempts struct {
	sync.Mutex
	since time.Time
	count int
}

func allowAdminAttempt() bool {
	adminAttempts.Lock()
	defer adminAttempts.Unlock()
	if time.Since(adminAttempts.since) >= time.Minute {
		adminAttempts.since = time.Now()
		adminAttempts.count = 0
	}
	adminAttempts.count++
	return adminAttempts.count <= 5
}

func password(s string, salt []byte) ([]byte, error) {
	// Bound CPU work when several friends sign in together.
	select {
	case hashSlots <- struct{}{}:
		defer func() { <-hashSlots }()
	case <-time.After(5 * time.Second):
		return nil, fail(429, "Много запросов. Попробуйте ещё раз.")
	}
	return pbkdf2.Key(sha256.New, s, salt, 600000, 32)
}

const adminIdentity = "admin"

func loginKey(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// Older identity keys contained a NUL between the last and first names.
// Keep their readable form until the owner chooses a separate login.
func migrateLogins() error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT id,identity,EXISTS(SELECT 1 FROM admins WHERE uid=users.id)
		FROM users WHERE instr(identity,char(0))>0 ORDER BY id`)
	if err != nil {
		return err
	}
	type account struct {
		id  int
		key string
	}
	var old []account
	for rows.Next() {
		var a account
		var admin bool
		if err := rows.Scan(&a.id, &a.key, &admin); err != nil {
			rows.Close()
			return err
		}
		a.key = loginKey(strings.ReplaceAll(a.key, "\x00", " "))
		if admin {
			a.key = adminIdentity
		}
		old = append(old, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, a := range old {
		// Different compound names can yield the same space-separated login.
		key := a.key
		for {
			res, err := tx.Exec("UPDATE OR IGNORE users SET identity=? WHERE id=?", key, a.id)
			if err != nil {
				return err
			}
			n, err := res.RowsAffected()
			if err != nil {
				return err
			}
			if n > 0 {
				break
			}
			key += "-" + strconv.Itoa(a.id)
		}
	}
	return tx.Commit()
}

func checkLogin(key string) error {
	if key == adminIdentity {
		return fail(409, "Этот логин зарезервирован")
	}
	if !valid(key, 50) || strings.IndexFunc(key, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("._-", r)
	}) >= 0 {
		return fail(400, "Логин — до 50 символов. Используйте буквы, цифры, точку, дефис или подчёркивание.")
	}
	return nil
}

func setLogin(w http.ResponseWriter, r *http.Request, id int, i input) error {
	key := loginKey(i.Login)
	if err := checkLogin(key); err != nil {
		return err
	}
	res, err := db.Exec("UPDATE OR IGNORE users SET identity=? WHERE id=? AND instr(identity,' ')>0 AND "+ordinaryUser, key, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return fail(409, "Логин уже занят или выбран ранее. Обновите профиль.")
	}
	return err
}

func validName(s string) bool {
	return valid(strings.TrimSpace(s), 50) && !strings.ContainsRune(s, 0)
}
func session(tx *sql.Tx, id int) (string, error) {
	t := newToken()
	now := time.Now().Unix()
	if _, e := tx.Exec("DELETE FROM sessions WHERE expires<=?", now); e != nil {
		return "", e
	}
	_, e := tx.Exec("INSERT INTO sessions VALUES(?,?,?)", tokenHash(t), id, now+lifetime)
	return t, e
}
func finish(w http.ResponseWriter, tx *sql.Tx, id int) error {
	t, e := session(tx, id)
	if e != nil {
		return e
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	cookie(w, t, lifetime)
	return nil
}
func register(w http.ResponseWriter, r *http.Request, id int, i input) error {
	if !validName(i.First) || !validName(i.Last) {
		return fail(400, "Введите имя и фамилию до 50 символов")
	}
	if reservedName(i) {
		return fail(409, "Это имя зарезервировано")
	}
	key := loginKey(i.Login)
	if e := checkLogin(key); e != nil {
		return e
	}
	if n := utf8.RuneCountInString(i.Password); n < 3 || n > 30 {
		return fail(400, "Введите пароль от 3 до 30 символов")
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	hash, e := password(i.Password, salt)
	if e != nil {
		return e
	}
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	res, e := tx.Exec("INSERT INTO users(first,last,identity,salt,hash,created) VALUES(?,?,?,?,?,?) ON CONFLICT(identity) DO NOTHING", strings.TrimSpace(i.First), strings.TrimSpace(i.Last), key, salt, hash, time.Now().Unix())
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if e != nil {
		return e
	}
	if n == 0 {
		return fail(409, "Этот логин уже занят")
	}
	uid, e := res.LastInsertId()
	if e != nil {
		return e
	}
	return finish(w, tx, int(uid))
}
func login(w http.ResponseWriter, r *http.Request, id int, i input) error {
	key := loginKey(i.Login)
	if key == adminIdentity && !allowAdminAttempt() {
		return fail(429, "Повторите вход через минуту")
	}
	if key == "" || i.Password == "" {
		return fail(400, "Введите логин и пароль")
	}
	var salt, hash []byte
	e := db.QueryRow("SELECT id,salt,hash FROM users WHERE identity=?", key).Scan(&id, &salt, &hash)
	if e != nil && e != sql.ErrNoRows {
		return e
	}
	if e == sql.ErrNoRows {
		salt = make([]byte, 16)
	}
	actual, e := password(i.Password, salt)
	if e != nil {
		return e
	}
	if subtle.ConstantTimeCompare(actual, hash) != 1 {
		return fail(401, "Проверьте логин и пароль")
	}
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	return finish(w, tx, id)
}
func logout(w http.ResponseWriter, r *http.Request, id int, i input) error {
	c, _ := r.Cookie("byk_session")
	_, e := db.Exec("DELETE FROM sessions WHERE token=?", tokenHash(c.Value))
	if e == nil {
		cookie(w, "", -1)
	}
	return e
}
func removeUser(w http.ResponseWriter, r *http.Request, id int, i input) error {
	var salt, hash []byte
	if e := db.QueryRow("SELECT salt,hash FROM users WHERE id=?", id).Scan(&salt, &hash); e != nil {
		return e
	}
	actual, e := password(i.Password, salt)
	if e != nil {
		return e
	}
	if subtle.ConstantTimeCompare(actual, hash) != 1 {
		return fail(403, "Неверный пароль")
	}
	e = change("DELETE FROM users WHERE id=? AND hash=?", id, hash)
	if e == nil {
		cookie(w, "", -1)
	}
	return e
}
