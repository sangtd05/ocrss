package server

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"github.com/sangtd05/ocrss/src/server/middleware"
)

type AuthProvider interface {
	Middleware(next http.Handler) http.HandlerFunc
	IsAuthenticated(request *http.Request) bool
	Authenticate(rw http.ResponseWriter, username, password string) bool
	Logout(rw http.ResponseWriter)
	FeverAPIKey(request *http.Request) string
}

type localAuth struct {
	Username string
	Password string
	BasePath string
	feverKey string
}

func NewLocalAuthProvider(username, password, basepath string) AuthProvider {
	auth := &localAuth{Username: username, Password: password, BasePath: basepath}
	key, err := pbkdf2.Key(sha256.New, username+":"+password, []byte(username), 210000, 32)
	if err == nil {
		auth.feverKey = hex.EncodeToString(key)
	}
	return auth
}

func (a *localAuth) Middleware(next http.Handler) http.HandlerFunc {
	return middleware.LocalAuth(next, a.Username, a.Password, a.BasePath)
}

func (a *localAuth) IsAuthenticated(r *http.Request) bool {
	return middleware.IsAuthenticated(r, a.Username, a.Password)
}

func (a *localAuth) Authenticate(rw http.ResponseWriter, username, password string) bool {
	if !middleware.StringsEqual(username, a.Username) || !middleware.StringsEqual(password, a.Password) {
		return false
	}
	middleware.Authenticate(rw, a.Username, a.Password, a.BasePath)
	return true
}

func (a *localAuth) Logout(rw http.ResponseWriter) {
	middleware.Logout(rw, a.BasePath)
}

func (a *localAuth) FeverAPIKey(r *http.Request) string {
	return a.feverKey
}
