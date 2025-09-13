package notification

import (
	"backend-microservice/pkg/db"
	ws "backend-microservice/pkg/websocket"
	"errors"
	"fmt"
	"time"
)

func addToGroup(userId, groupId int) error {
	_, err := db.Statements["addToGroup"].Exec(groupId, userId)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	//if err := addToEvents(userId, groupId); err != nil {return err}

	if _, err := db.Statements["addGroupChatStatus"].Exec(groupId, userId); err != nil {
		return errors.New("database error")
	}

	return nil
}

func addFollower(sender, receiver int) error {
	_, err := db.Statements["addFollower"].Exec(sender, receiver)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	if _, err := db.Statements["addChatStatus"].Exec(sender, receiver); err != nil {
		return errors.New("database error")
	}
	if _, err := db.Statements["addChatStatus"].Exec(receiver, sender); err != nil {
		return errors.New("database error")
	}
	return nil
}

func sortNotifications(n Notification, ns *Notifications) {
	switch n.Type {
	case "invite":
		i := ws.GroupNotification{Id: n.Id, From: n.Sender, Username: n.Username, GroupId: n.Group_id, Title: n.GroupTitle, Type: n.Type, Seen: n.Seen}
		ns.Invite = append(ns.Invite, i)
	case "request":
		r := ws.GroupNotification{Id: n.Id, From: n.Sender, Username: n.Username, GroupId: n.Group_id, Title: n.GroupTitle, Type: n.Type, Seen: n.Seen}
		ns.Request = append(ns.Request, r)
	case "event":
		e := ws.EventNotification{Id: n.Id, From: n.Sender, Username: n.Username, EventId: n.Event_id, Title: n.EventTitle, GroupId: n.Group_id, Type: n.Type, Seen: n.Seen}
		ns.Event = append(ns.Event, e)
	case "follow":
		f := ws.FollowRequestNotification{Id: n.Id, From: n.Sender, Username: n.Username, Type: n.Type, Seen: n.Seen}
		ns.Follow = append(ns.Follow, f)
	}
}

func addToEvents(userId, groupId int) error {
	rows, err := db.Statements["getActiveEventId"].Query(groupId, time.Now())
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	event_ids := []int{}

	for rows.Next() {
		id := 0
		if err := rows.Scan(&id); err != nil {
			fmt.Println(err.Error())
			return err
		}
		event_ids = append(event_ids, id)
	}

	for id := range event_ids {
		_, err := db.Statements["changeEventStatus"].Exec(id, userId, 0)
		if err != nil {
			fmt.Println(err.Error())
			return err
		}
	}

	return nil
}
