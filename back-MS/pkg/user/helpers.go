package user

import (
	"backend-microservice/pkg/db"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func RegisterToDb(user User) (string, error) {
	res, err := db.Statements["registerUser"].Exec(user.Email, user.Username, user.Password, user.FirstName, user.LastName, user.Birthday, user.Nickname, user.AboutMe, user.ImagePath, 1)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed: user.email") {
			return "", errors.New("email already exists")
		}
		if strings.Contains(err.Error(), "UNIQUE constraint failed: user.username") {
			return "", errors.New("username already exists")
		}
		return "", fmt.Errorf("database error: %w", err)
	}

	idInt, err := res.LastInsertId()
	if err != nil {
		return "", fmt.Errorf("database error: %w", err)
	}

	return strconv.Itoa(int(idInt)), nil
}

func NewUserChatStatus(userId string) {
	sender, _ := strconv.Atoi(userId)
	var ids []string
	rows, err := db.Statements["getAllUsers"].Query(userId)
	if err != nil {
		fmt.Println(err)
	}
	defer rows.Close()
	for rows.Next() {
		c := ""
		err = rows.Scan(&c)
		if err != nil {
			fmt.Println(err)
		}

		ids = append(ids, c)

	}

	for i := 0; i < len(ids); i++ {
		receiver, _ := strconv.Atoi(ids[i])
		_, err := db.Statements["addChatStatus"].Exec(sender, receiver)
		if err != nil {
			fmt.Println(err)
		}

	}
	for i := 0; i < len(ids); i++ {
		receiver, _ := strconv.Atoi(ids[i])
		_, err := db.Statements["addChatStatus"].Exec(receiver, sender)
		if err != nil {
			fmt.Println(err)
		}

	}
}
