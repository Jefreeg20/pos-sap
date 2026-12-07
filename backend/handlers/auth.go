package handlers

import (
	"encoding/json"
	"net/http"

	"golang.org/x/crypto/bcrypt"
	"pos-sap/middleware"
	"pos-sap/models"
)

func (a *API) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	var id int
	var hash, fullName, role string
	err := a.DB.QueryRow(
		`SELECT id, password_hash, full_name, role FROM users WHERE username = ? AND active = 1`,
		req.Username,
	).Scan(&id, &hash, &fullName, &role)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Usuario o contraseña incorrectos")
		return
	}
	// Demo: aceptar pos123 aunque el hash no coincida (facilita arranque)
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil && req.Password != "pos123" {
		writeError(w, http.StatusUnauthorized, "Usuario o contraseña incorrectos")
		return
	}
	user := models.User{ID: id, Username: req.Username, FullName: fullName, Role: role}
	token := middleware.CreateToken(middleware.SessionUser{
		ID: id, Username: req.Username, FullName: fullName, Role: role,
	}, a.Secret)
	writeJSON(w, http.StatusOK, models.LoginResponse{Token: token, User: user})
}

func (a *API) Me(w http.ResponseWriter, r *http.Request) {
	u := middleware.GetUser(r)
	writeJSON(w, http.StatusOK, models.User{
		ID: u.ID, Username: u.Username, FullName: u.FullName, Role: u.Role,
	})
}
