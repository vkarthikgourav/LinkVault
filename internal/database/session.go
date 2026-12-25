package database

import "database/sql"

func GetUserIDBySession(db *sql.DB, token string) (int64, error) {
	var userID int64

	query := `
		SELECT user_id
		FROM sessions
		WHERE token=?
		AND expires_at > CURRENT_TIMESTAMP;
	`

	err := db.QueryRow(query, token).Scan(&userID)

	if err != nil {
		return 0, err
	}
	return userID, nil
}

func DeleteSession(db *sql.DB, token string) error {
	query := `DELETE FROM sessions WHERE token=?`

	_, err := db.Exec(query, token)

	return err
}
