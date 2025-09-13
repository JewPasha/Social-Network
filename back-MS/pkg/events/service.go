package events

import (
	"backend-microservice/pkg/db"
	ws "backend-microservice/pkg/websocket"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) NewEvent(evt Event) error {

	evt.CreatedAt = time.Now()

	isMember, err := isAMember(evt.Creator, evt.Group)
	if err != nil {
		return err
	}
	if !isMember {
		return errors.New("not a member")
	}

	res, err := db.Statements["createEvent"].Exec(evt.Title, evt.Description, evt.Creator, evt.Date, evt.Group, evt.CreatedAt)
	if err != nil {
		fmt.Print("error creating event: ")
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		fmt.Print("error getting id: ")
		return err
	}
	evt.Id = int(id)

	_, err = db.Statements["changeEventStatus"].Exec(id, evt.Creator, 1)
	if err != nil {
		fmt.Print("error changing event status: ")
		return err
	}

	if err := saveNotifications(evt); err != nil {
		return err
	}

	return nil

}

func (s *Service) GetEvents(userId, groupId int) ([]EventWithStatus, error) {
	events, err := getEvents(groupId, userId)
	if err != nil {
		fmt.Println("kas kala on")
		return events, err
	}

	if len(events) == 0 {
		return events, errors.New("group does not exist")
	}

	isMember, err := isAMember(userId, groupId)
	if err != nil {
		fmt.Println(err)
		return events, err
	}

	if !isMember {
		return events, errors.New("user is not a member")
	}

	return events, nil
}

func (s *Service) ChangeStatus(userId, groupId, eventId int, status bool) error {
	id := 0
	if err := db.Statements["statusChangeAllowed"].QueryRow(groupId, eventId, userId).Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return err
		}
		fmt.Println(err)
		return err
	}

	_, err := db.Statements["changeEventStatus"].Exec(eventId, userId, status)
	if err != nil {
		fmt.Println(err)
		return err
	}

	_, err = db.Statements["deleteEventNotification"].Exec(userId, eventId, groupId)
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func isAMember(userId, groupId int) (bool, error) {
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

func saveNotifications(evt Event) error {
	users := []int{}
	rows, err := db.Statements["getMembers"].Query(evt.Group)
	if err != nil {
		fmt.Print("error getting members: ")

		return err
	}

	for rows.Next() {
		u := EventAttendent{}
		err := rows.Scan(&u.Id, &u.Username)
		if err != nil {
			fmt.Print("error scanning members: ")

			return err
		}
		users = append(users, u.Id)
	}

	if len(users) > 1 {
		for _, v := range users {
			if v != evt.Creator {
				user := strconv.Itoa(v)
				res, err := db.Statements["eventNotification"].Exec(strconv.Itoa(evt.Creator), user, "event", strconv.Itoa(evt.Id), strconv.Itoa(evt.Group))
				if err != nil {
					fmt.Print("error inserting notifications: ")

					return err
				}
				notifId, err := res.LastInsertId()
				if err != nil {

					return err
				}

				creatorUserName := getCreator(evt.Creator)
				data := ws.EventNotification{Id: int(notifId), From: evt.Creator, Username: creatorUserName, EventId: evt.Id, Title: evt.Title, GroupId: evt.Group, Type: "event", Seen: false}

				ws.SendNotification(data, v)

			}
		}
	}

	return nil
}

func getCreator(id int) string {
	username := ""
	if err := db.Statements["getUsername"].QueryRow(id).Scan(&username); err != nil {
		fmt.Println(err)
	}
	return username
}

func getEvents(groupId, userId int) ([]EventWithStatus, error) {
	events := []EventWithStatus{}
	rows, err := db.Statements["getEvents"].Query(groupId, userId)
	if err != nil {
		fmt.Println(err)
		return events, err
	}

	for rows.Next() {
		e := EventWithStatus{}
		status := sql.NullBool{}
		err := rows.Scan(&e.Id, &e.Title, &e.Description, &e.Creator, &e.Date, &e.Group, &e.CreatedAt, &status)
		if err != nil {
			fmt.Println(err)
			return events, err
		}
		if status.Valid {
			if status.Bool {
				e.Status = Going
			} else {
				e.Status = NotGoing
			}
		} else {
			e.Status = UnknownGoing
		}
		events = append(events, e)
	}
	return events, nil
}
