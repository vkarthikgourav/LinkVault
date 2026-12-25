package auth

import (
	"database/sql"

	"linkvault/internal/database"
)

func AuthenticateUser(db *sql.DB, email, password string) (database.User, error) {
	user, err := database.GetUserByEmail(db, email)

	if err != nil {
		return database.User{}, err
	}

	err = CheckPassword(password, user.PasswordHash)
	if err != nil {
		return database.User{}, err
	}

	return user, nil
}
