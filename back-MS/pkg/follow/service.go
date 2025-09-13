package follow

import (
	"backend-microservice/pkg/db"
	ws "backend-microservice/pkg/websocket"
	"database/sql"
	"errors"
	"fmt"
	"log"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) FollowRequestPending(userId, targetId int) (bool, error) {
	sender := 0

	err := db.Statements["followPending"].QueryRow(userId, targetId).Scan(&sender)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		fmt.Println(err.Error())
		return false, err
	}

	return true, nil
}

func (s *Service) AddFollowRequest(userID, targetID int) (err error) {
	res, err := db.Statements["followRequestNotification"].Exec(userID, targetID)
	if err != nil {
		log.Printf("Error while adding follow request notification: %s", err)
		return
	}

	notifId, err := res.LastInsertId()
	if err != nil {
		log.Printf("Error while getting notification id: %s", err)
		return
	}

	data := ws.FollowRequestNotification{
		Id:   int(notifId),
		From: userID,
		Type: "follow",
	}
	if err := db.Statements["getUsername"].QueryRow(userID).Scan(&data.Username); err != nil {
		log.Printf("Error while getting username: %s", err)
	}
	ws.SendNotification(data, targetID)
	return
}

func (s *Service) RespondToRequest(userID, targetID int, accept bool) (err error) {
	if accept {
		if _, err := db.Statements["addFollower"].Exec(targetID, userID); err != nil {
			log.Printf("Error while adding follower: %s", err)
			return errors.New("database error")
		}
		db.Statements["addChatStatus"].Exec(targetID, userID)
		db.Statements["addChatStatus"].Exec(userID, targetID)
	}
	if _, err := db.Statements["removeFollowRequest"].Exec(targetID, userID); err != nil {
		log.Printf("Error while removing follow request: %s", err)
		return errors.New("database error")
	}
	if accept {
		data := ws.FollowResponseNotification{
			From:     userID,
			Type:     "followresponse",
			Accepted: true,
		}
		ws.SendNotification(data, targetID)
	}
	return
}
