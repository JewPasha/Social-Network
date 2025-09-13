package post

import (
	"backend-microservice/pkg/db"
	"backend-microservice/pkg/utils"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"
)

func AccessToPost(userID int, post ResponsePost) bool {
	if userID == post.AuthorID || post.Visibility == "public" {
		return true
	} else if post.GroupID != 0 {
		isMember, _ := isMember(userID, post.GroupID)
		return isMember
	} else if post.Visibility == "private" {
		return utils.IsFollower(userID, post.AuthorID)
	} else if post.Visibility == "selected" {
		return utils.IsSelected(userID, post.ID)
	}
	return false
}

func isMember(userId, groupId int) (bool, error) {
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

func addPostToDb(post Post) (id int, err error) {

	res, err := db.Statements["newPost"].Exec(post.ParentID, post.AuthorID, post.Text, post.Visibility, time.Now(), post.GroupID)
	if err != nil {
		fmt.Println(err)
		return
	}
	id64, err := res.LastInsertId()
	id = int(id64)

	if post.Visibility == "selected" {
		for _, username := range post.Access {
			if username != "" {
				var accessUserID int
				if err := db.Statements["getUserID"].QueryRow(username).Scan(&accessUserID); err == nil {
					_, err := db.Statements["addSelected"].Exec(id, accessUserID)
					if err != nil {
						fmt.Println(err)
					}
				}
			}
		}
	}

	return
}

func removePostFromDb(id int) {
	_, err := db.Statements["deletePost"].Exec(id)
	if err != nil {
		log.Println(err)
	}
}
