package notification

import (
	"backend-microservice/pkg/db"
	ws "backend-microservice/pkg/websocket"
	"database/sql"
	"fmt"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) Get(id int) (Notifications, error) {
	notifications := Notifications{Invite: []ws.GroupNotification{}, Request: []ws.GroupNotification{}, Event: []ws.EventNotification{}, Follow: []ws.FollowRequestNotification{}}

	rows, err := db.Statements["getNotifications"].Query(id)
	if err != nil {
		fmt.Println(err.Error())
		return notifications, err
	}
	defer rows.Close()

	unsortedNotifications := []Notification{}

	for rows.Next() {
		n := Notification{}
		gt := sql.NullString{}
		et := sql.NullString{}
		err := rows.Scan(&n.Id, &n.Sender, &n.Receiver, &n.Type, &n.Event_id, &n.Group_id, &n.Seen, &n.Username, &gt, &et)
		if err != nil {
			fmt.Println(err.Error())
			return notifications, err
		}
		if gt.Valid {
			n.GroupTitle = gt.String
		}
		if et.Valid {
			n.EventTitle = et.String
		}
		unsortedNotifications = append(unsortedNotifications, n)
	}

	for _, v := range unsortedNotifications {
		sortNotifications(v, &notifications)
	}

	return notifications, nil
}

func (s *Service) MarkSeen(id int) error {
	_, err := db.Statements["notificationsSeen"].Exec(id)
	if err != nil {
		fmt.Println(err.Error())
	}
	return nil
}

func (s *Service) Respond(n NotificationResponse) error {
	res, err := db.Statements["deleteNotification"].Exec(n.Sender, n.Receiver, n.Type, n.Event_id, n.Group_id)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	if rows == 0 {
		return err
	}

	if n.Response || n.Type == "event" {
		switch n.Type {
		case "request":
			if err = addToGroup(n.Sender, n.Group_id); err != nil {
				return err
			}
		case "invite":
			if err = addToGroup(n.Receiver, n.Group_id); err != nil {
				return err
			}
		case "follow":
			if err = addFollower(n.Sender, n.Receiver); err != nil {
				return err
			}

		default:
			return err
		}
	}

	return nil
}

func (s *Service) Unseen(id int) (int, error) {
	rows, err := db.Statements["getUnseen"].Query(id)
	if err != nil {
		fmt.Println(err.Error())
		return 0, err
	}
	defer rows.Close()

	num := 0

	for rows.Next() {
		n := 0
		if err := rows.Scan(&n); err != nil {
			fmt.Println(err.Error())
			return 0, err
		}
		num += 1
	}

	return num, nil
}
