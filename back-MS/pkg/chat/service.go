package chat

import (
	"backend-microservice/pkg/db"
	"backend-microservice/pkg/utils"
	ws "backend-microservice/pkg/websocket"
	"database/sql"
	"errors"
	"fmt"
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

func (s *Service) All(userId int) ([]Chat, error) {
	privChats, err := GetChats("getPrivateChats", "private", userId)
	if err != nil {
		return nil, err
	}
	for i, chat := range privChats {
		if _, ok := ws.Clients.Load(chat.Id); ok {
			privChats[i].Online = true
		}
	}
	groupChats, err := GetChats("getGroupChats", "group", userId)
	if err != nil {
		return nil, err
	}
	allChats := append(privChats, groupChats...)
	return allChats, nil
}

func GetChats(query, t string, userId int) ([]Chat, error) {
	chats := []Chat{}
	rows, err := db.Statements[query].Query(userId)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		c := Chat{}
		seen := sql.NullBool{}
		err = rows.Scan(&c.Id, &c.Name, &seen)
		if err != nil {
			fmt.Println(err)
			return nil, err
		}
		if seen.Valid {
			c.Seen = seen.Bool
		} else {
			c.Seen = true
		}
		c.Type = t
		c.Online = false
		chats = append(chats, c)
	}
	return chats, nil
}

func (s *Service) HasChatAccess(user int, chatType string, id int) (access bool, err error) {
	switch chatType {
	case "private":
		if utils.IsPublic(id) || utils.IsFollower(user, id) || utils.IsFollowee(user, id) {
			return true, nil
		}
		return false, errors.New("cannot send message to that user")
	case "group":
		if access, _ := utils.IfIsMember(user, id); access {
			return true, nil
		}
		return false, errors.New("cannot send message to that group")
	}

	return
}

func (s *Service) GetChatMessages(user int, chatType string, id int, start int, limit int) (messages Messages, err error) {
	var rows *sql.Rows
	switch chatType {
	case "private":
		rows, err = db.Statements["getPrivateChatMessages"].Query(user, id, start, limit)
	case "group":
		rows, err = db.Statements["getGroupChatMessages"].Query(id, start, limit)
	}
	if err != nil {
		return
	}

	defer rows.Close()
	for rows.Next() {
		message := Message{}
		if err = rows.Scan(&message.SenderID, &message.Time, &message.Message, &message.Id); err != nil {
			return
		}
		message.Sender, err = utils.GetUserByID(message.SenderID)
		if err != nil {
			return
		}

		messages.Messages = append(messages.Messages, message)
	}

	return
}

func (s *Service) AddChatMessage(user int, chatType string, id int, message string) (err error) {
	if err = ValidateMessageText(message); err != nil {
		return err
	}

	messageTime := time.Now()
	userFrom, err := utils.GetUserByID(user)
	if err != nil {
		return err
	}

	switch chatType {
	case "private":
		if _, err := db.Statements["addPrivateChatMessage"].Exec(user, id, messageTime, message); err != nil {
			return err
		}

		var userTo string
		userTo, err = utils.GetUserByID(id)
		if err != nil {
			return err
		}

		_, err = db.Statements["updateChatStatus"].Exec(false, user, id)
		if err != nil {
			fmt.Println(err)
			return errors.New("database error")
		}

		data := ws.MessageNotification{
			Type:         "messagePrivate",
			FromID:       user,
			FromUsername: userFrom,
			ToID:         id,
			ToName:       userTo,
			Time:         messageTime,
			Message:      message,
		}
		ws.SendNotification(data, id)

		return
	case "group":
		if _, err := db.Statements["addGroupChatMessage"].Exec(user, id, messageTime, message); err != nil {
			return err
		}

		var groupTo string
		groupTo, err = utils.GetGroupNameByID(id)
		if err != nil {
			return err
		}

		data := ws.MessageNotification{
			Type:         "messageGroup",
			FromID:       user,
			FromUsername: userFrom,
			ToID:         id,
			ToName:       groupTo,
			Time:         messageTime,
			Message:      message,
		}

		var groupMembers []GroupUserList
		groupMembers, err = Members(user, id) // toto group menbers

		for _, member := range groupMembers {
			if member.Id != user {
				_, err := db.Statements["updateGroupChatStatus"].Exec(false, id, member.Id)
				if err != nil {
					fmt.Println(err)
					return errors.New("database error")
				}

				ws.SendNotification(data, member.Id)
			}
		}

		return
	}

	return
}

func Members(userId, groupId int) ([]GroupUserList, error) {
	members := []GroupUserList{}

	rows, err := db.Statements["getMembers"].Query(groupId)
	if err != nil {
		fmt.Println(err)
		return members, err
	}

	for rows.Next() {
		m := GroupUserList{}
		err := rows.Scan(&m.Id, &m.Username)
		if err != nil {
			fmt.Println(err)
			return members, err
		}
		members = append(members, m)
	}

	if len(members) == 0 {
		return members, errors.New("group does not exist")
	}

	isMember, err := utils.IfIsMember(userId, groupId)
	if err != nil {
		return members, err
	}
	if !isMember {
		return members, errors.New("user is not a member")
	}

	return members, nil
}

func (s *Service) UpdateChatStatus(sender, receiver int, status bool, t string) error {
	if t == "private" {
		_, err := db.Statements["updateChatStatus"].Exec(status, sender, receiver)
		if err != nil {
			fmt.Println(err)
			return errors.New("database error")
		}
	} else {
		_, err := db.Statements["updateGroupChatStatus"].Exec(status, sender, receiver)
		if err != nil {
			fmt.Println(err)
			return errors.New("database error")
		}
	}
	return nil
}
