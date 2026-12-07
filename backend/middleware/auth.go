package middleware

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type ctxKey string

const UserCtxKey ctxKey = "user"

type SessionUser struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	FullName string `json:"fullName"`
	Role     string `json:"role"`
	Exp      int64  `json:"exp"`
}

func CreateToken(u SessionUser, secret string) string {
	u.Exp = time.Now().Add(12 * time.Hour).Unix()
	b, _ := json.Marshal(u)
	raw := base64.StdEncoding.EncodeToString(b) + "." + simpleSign(string(b), secret)
	return base64.StdEncoding.EncodeToString([]byte(raw))
}

func ParseToken(token, secret string) (*SessionUser, bool) {
	decoded, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return nil, false
	}
	parts := strings.SplitN(string(decoded), ".", 2)
	if len(parts) != 2 {
		return nil, false
	}
	payload, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, false
	}
	if parts[1] != simpleSign(string(payload), secret) {
		return nil, false
	}
	var u SessionUser
	if err := json.Unmarshal(payload, &u); err != nil {
		return nil, false
	}
	if time.Now().Unix() > u.Exp {
		return nil, false
	}
	return &u, true
}

func simpleSign(payload, secret string) string {
	sum := 0
	for i, c := range payload + secret {
		sum += int(c) * (i + 1)
	}
	return base64.StdEncoding.EncodeToString([]byte{byte(sum >> 8), byte(sum)})
}

func Auth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if !strings.HasPrefix(h, "Bearer ") {
				http.Error(w, `{"error":"no autorizado"}`, http.StatusUnauthorized)
				return
			}
			u, ok := ParseToken(strings.TrimPrefix(h, "Bearer "), secret)
			if !ok {
				http.Error(w, `{"error":"token inválido"}`, http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), UserCtxKey, u)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUser(r *http.Request) *SessionUser {
	u, _ := r.Context().Value(UserCtxKey).(*SessionUser)
	return u
}
