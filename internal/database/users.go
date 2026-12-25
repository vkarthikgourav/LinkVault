package database

import "database/sql"

type User struct {
	ID           int64
	Username     string
	Email        string
	PasswordHash string
}

func CreateUser(db *sql.DB, username, email, passwordHash string) (int64, error) {
	query := `
		INSERT INTO users (username, email, password_hash) VALUES (?,?,?);
	`

	result, err := db.Exec(query, username, email, passwordHash)

	if err != nil {
		return 0, err
	}

	userID, err := result.LastInsertId()

	if err != nil {
		return 0, err
	}

	return userID, nil
}

func GetUserByEmail(db *sql.DB, email string) (User, error) {
	var user User

	query := `
		SELECT id, username, email, password_hash FROM users WHERE email=?;
	`

	err := db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
	)

	if err != nil {
		return User{}, err
	}

	return user, nil
}
