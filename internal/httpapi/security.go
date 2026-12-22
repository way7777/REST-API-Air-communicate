package httpapi

import (
	"aviamess/internal/service"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"strings"
)

type login struct {
	user service.Principal
	hash []byte
	key  [32]byte
}

type Security struct{ accounts map[string]login }

func NewSecurity(adminPassword, pilotPassword string, pilotID int) (*Security, error) {
	if pilotID < 1 || pilotID > 2147483647 {
		return nil, errors.New("PILOT_ID должен быть положительным")
	}
	if adminPassword == pilotPassword {
		return nil, errors.New("задайте разные ADMIN_PASSWORD и PILOT_PASSWORD")
	}
	s := &Security{accounts: make(map[string]login)}
	for _, item := range []struct {
		user     service.Principal
		password string
	}{
		{service.Principal{Username: "admin", Role: service.Admin}, adminPassword},
		{service.Principal{Username: "pilot", Role: service.Pilot, PilotID: pilotID}, pilotPassword},
	} {
		if strings.TrimSpace(item.password) == "" || len(item.password) > 72 {
			return nil, errors.New("задайте непустые ADMIN_PASSWORD и PILOT_PASSWORD до 72 байт")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(item.password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		a := login{user: item.user, hash: hash}
		rand.Read(a.key[:])
		s.accounts[a.user.Username] = a
	}
	return s, nil
}

type userKey struct{}

func current(r *http.Request) service.Principal {
	u, _ := r.Context().Value(userKey{}).(service.Principal)
	return u
}

func (s *Security) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		name, password, ok := r.BasicAuth()
		a, known := s.accounts[name]
		if !ok || !known || len(password) > 72 || bcrypt.CompareHashAndPassword(a.hash, []byte(password)) != nil {
			w.Header().Set("WWW-Authenticate", `Basic realm="aviamess", charset="UTF-8"`)
			writeError(w, 401, "Необходимы верные имя пользователя и пароль")
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" && !validToken(r, a) {
			writeError(w, 403, "Недействительный CSRF-токен")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, a.user)))
	})
}

func sign(nonce string, a login) string {
	mac := hmac.New(sha256.New, a.key[:])
	mac.Write([]byte(nonce))
	return nonce + "." + hex.EncodeToString(mac.Sum(nil))
}

func validToken(r *http.Request, a login) bool {
	cookie, err := r.Cookie("XSRF-TOKEN")
	token := r.Header.Get("X-XSRF-TOKEN")
	return err == nil && len(token) == 97 && hmac.Equal([]byte(cookie.Value), []byte(token)) && hmac.Equal([]byte(token), []byte(sign(token[:32], a)))
}

func (s *Security) csrf(w http.ResponseWriter, r *http.Request) {
	var nonce [16]byte
	rand.Read(nonce[:])
	token := sign(hex.EncodeToString(nonce[:]), s.accounts[current(r).Username])
	http.SetCookie(w, &http.Cookie{Name: "XSRF-TOKEN", Value: token, Path: "/", SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil})
	jsonResponse(w, 200, map[string]string{"token": token, "headerName": "X-XSRF-TOKEN"})
}

func profile(w http.ResponseWriter, r *http.Request) {
	u := current(r)
	result := map[string]any{"username": u.Username, "roles": []string{u.Role}}
	if u.PilotID > 0 {
		result["pilotId"] = u.PilotID
	}
	jsonResponse(w, 200, result)
}

type permission int

const (
	adminOnly permission = iota
	ownPilot
	ownFlight
)

func denied(w http.ResponseWriter) {
	writeError(w, http.StatusForbidden, "Доступ запрещён")
}
