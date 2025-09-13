package utils

import (
	"backend-microservice/pkg/db"
	"database/sql"
	"errors"
	"fmt"
)

type UserListEntry struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

func IsFollower(follower, followee int) bool {
	var res int
	if err := db.Statements["isFollower"].QueryRow(follower, followee).Scan(&res); err != nil {
		return false
	}
	return res > 0
}

// TODO
func IsFollowee(followee, follower int) bool {
	return true
}
func IsPublic(userID int) bool {
	var status int
	if err := db.Statements["checkPublic"].QueryRow(userID).Scan(&status); err != nil {
		return false
	}
	return status == 1
}

func IsSelected(userID, postID int) bool {
	post := 0
	id := 0
	if err := db.Statements["isSelected"].QueryRow(postID, userID).Scan(&post, &id); err != nil {
		return false
	}
	return true
}

func ProfilePublic(profileID int, public int) (err error) {
	if _, err := db.Statements["changePublic"].Exec(public, profileID); err != nil {
		return errors.New("database error")
	}
	return
}

func GetFollowers(profileID int) (followers []UserListEntry, err error) {
	rows, err := db.Statements["getFollowers"].Query(profileID)
	if err != nil {
		if err != sql.ErrNoRows {
			return followers, nil
		}
		return followers, errors.New("database error")
	}

	for rows.Next() {
		var user UserListEntry

		rows.Scan(&user.ID, &user.Username)

		followers = append(followers, user)
	}
	rows.Close()

	return
}

func GetFollowees(profileID int) (followees []UserListEntry, err error) {
	rows, err := db.Statements["getFollowees"].Query(profileID)
	if err != nil {
		if err != sql.ErrNoRows {
			return followees, nil
		}
		return followees, errors.New("database error")
	}

	for rows.Next() {
		var user UserListEntry

		rows.Scan(&user.ID, &user.Username)

		followees = append(followees, user)
	}
	rows.Close()

	return
}

func IfIsMember(userId, groupId int) (bool, error) {
	id := 0
	err := db.Statements["isMember"].QueryRow(userId, groupId).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		fmt.Println(err.Error())
		return false, err
	}
	return true, nil
}

func GetUserByID(userId int) (username string, err error) {
	if err = db.Statements["getUsername"].QueryRow(userId).Scan(&username); err != nil {
		return
	}
	return
}

func GetGroupNameByID(groupID int) (group string, err error) {
	if err = db.Statements["getGroupName"].QueryRow(groupID).Scan(&group); err != nil {
		return
	}
	return
}
