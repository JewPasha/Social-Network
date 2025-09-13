package utils

import (
	"database/sql"
	"errors"
	"net/http"

	"backend-microservice/pkg/db"
)

func CheckSession(r *http.Request) (id int, err error) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return 0, errors.New("no session")
	}

	if err := db.Statements["getSessionUserID"].QueryRow(cookie.Value).Scan(&id); err != nil {
		if err == sql.ErrNoRows {
			return 0, errors.New("user has no valid session")
		}

		return 0, errors.New("database error")
	}
	return
}
