package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"linkvault/internal/database"
	"net/http"
	"time"
)

func GenerateSessionToken() (string, error) {
	bytes := make([]byte, 32)

	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}

func CreateSession(db *sql.DB, userID int64) (string, error) {
	token, err := GenerateSessionToken()
	if err != nil {
		return "", err
	}

	expiresAt := time.Now().Add(24 * time.Hour)

	query := `
		INSERT INTO sessions (token, user_id, expires_at)
		VALUES (?,?,?);
	`

	_, err = db.Exec(query, token, userID, expiresAt)

	if err != nil {
		return "", err
	}

	return token, nil
}

func SetSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})
}

func GetUserIDBySession(db *sql.DB, token string) (int64, error) {
	return database.GetUserIDBySession(db, token)
}

func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
}
