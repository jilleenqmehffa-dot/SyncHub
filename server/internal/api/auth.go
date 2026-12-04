package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"synchub/server/internal/identity"
)

type userResponse struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
}

func HandlerWithAuth(db *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", Handler(db))
	mux.HandleFunc("POST /api/v1/sessions", func(w http.ResponseWriter, r *http.Request) {
		if !sameOrigin(r) {
			http.Error(w, "invalid origin", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		var input struct {
			Login    string `json:"login"`
			Password string `json:"password"`
		}
		if json.NewDecoder(r.Body).Decode(&input) != nil || input.Login == "" || input.Password == "" {
			http.Error(w, "invalid request", 400)
			return
		}
		var user userResponse
		var hash string
		err := db.QueryRow(r.Context(), `SELECT id, username, email, display_name, password_hash FROM users WHERE (lower(username)=lower($1) OR lower(email)=lower($1)) AND deleted_at IS NULL`, input.Login).Scan(&user.ID, &user.Username, &user.Email, &user.DisplayName, &hash)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "database unavailable", 503)
			return
		}
		if err != nil || !identity.VerifyPassword(hash, input.Password) {
			http.Error(w, "invalid credentials", 401)
			return
		}
		id, err := identity.ID()
		if err != nil {
			http.Error(w, "session unavailable", 500)
			return
		}
		token, tokenHash, err := identity.Token()
		if err != nil {
			http.Error(w, "session unavailable", 500)
			return
		}
		expires := time.Now().Add(30 * 24 * time.Hour)
		_, err = db.Exec(r.Context(), `INSERT INTO sessions (id, token_hash, user_id, expires_at) VALUES ($1,$2,$3,$4)`, id, tokenHash, user.ID, expires)
		if err != nil {
			http.Error(w, "database unavailable", 503)
			return
		}
		setCookie(w, r, token, expires)
		writeUser(w, user)
	})
	mux.HandleFunc("GET /api/v1/me", func(w http.ResponseWriter, r *http.Request) {
		user, err := currentUser(r.Context(), db, r)
		if err != nil {
			http.Error(w, "unauthorized", 401)
			return
		}
		writeUser(w, user)
	})
	mux.HandleFunc("DELETE /api/v1/sessions/current", func(w http.ResponseWriter, r *http.Request) {
		if !sameOrigin(r) {
			http.Error(w, "invalid origin", 403)
			return
		}
		cookie, err := r.Cookie("synchub_session")
		if err == nil {
			_, err = db.Exec(r.Context(), `UPDATE sessions SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL`, identity.TokenHash(cookie.Value))
			if err != nil {
				http.Error(w, "database unavailable", 503)
				return
			}
		}
		setCookie(w, r, "", time.Unix(0, 0))
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func currentUser(ctx context.Context, db *pgxpool.Pool, r *http.Request) (userResponse, error) {
	cookie, err := r.Cookie("synchub_session")
	if err != nil {
		return userResponse{}, err
	}
	var user userResponse
	err = db.QueryRow(ctx, `SELECT u.id, u.username, u.email, u.display_name FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND s.expires_at>now() AND u.deleted_at IS NULL`, identity.TokenHash(cookie.Value)).Scan(&user.ID, &user.Username, &user.Email, &user.DisplayName)
	return user, err
}

func writeUser(w http.ResponseWriter, user userResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(user)
}

func setCookie(w http.ResponseWriter, r *http.Request, token string, expires time.Time) {
	secure := r.TLS != nil || os.Getenv("COOKIE_SECURE") == "true"
	http.SetCookie(w, &http.Cookie{Name: "synchub_session", Value: token, Path: "/", Expires: expires, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
}

func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}
