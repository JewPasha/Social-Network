package group

import (
	"backend-microservice/pkg/db"
	"backend-microservice/pkg/utils"
	ws "backend-microservice/pkg/websocket"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"strconv"
	"strings"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) GCreate(g Group, img multipart.File, imgHeader *multipart.FileHeader) error {
	res, err := db.Statements["createGroup"].Exec(g.Title, g.Description, g.Creator)
	if err != nil {
		fmt.Print("error creating group: ")
		fmt.Println(err.Error())
		return err
	}

	groupId, err := res.LastInsertId()
	g.Id = int(groupId)

	if err != nil {
		fmt.Print("nothing inserted: ")
		fmt.Println(err.Error())
		return err
	}

	if img != nil {
		err = utils.SaveImage(s.db, img, imgHeader, strconv.Itoa(int(groupId)), "groups")
		if err != nil {
			fmt.Println(err.Error())
			_, dberr := db.Statements["deleteGroup"].Exec(int(groupId))
			if dberr != nil {
				fmt.Println(err.Error())
			}
		}
	}

	if err := db.Statements["getGroupImagePath"].QueryRow(int(groupId)).Scan(&g.Image_path); err != nil {
		fmt.Print("no image path found: ")
		fmt.Println(err.Error())
		return err
	}

	_, err = db.Statements["addToGroup"].Exec(g.Id, g.Creator)
	if err != nil {
		fmt.Print("could not add to group")
		fmt.Println(err.Error())
		return err
	}

	if _, err := db.Statements["addGroupChatStatus"].Exec(groupId, g.Creator); err != nil {
		log.Printf("Error while creating chat status: %s", err)
		return errors.New("database error")
	}

	return err
}

func (s *Service) GInfo(userId, groupId int) (GroupInfo, error) {
	gr := GroupInfo{}

	err := db.Statements["getGroupInfo"].QueryRow(groupId).Scan(&gr.Id, &gr.Title, &gr.Description, &gr.Image_path, &gr.Creator)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return gr, errors.New("group does not exist")
		}
		fmt.Println(err.Error())
		return gr, err
	}

	gr.Member, err = isMember(userId, groupId)
	if err != nil {
		return gr, err
	}

	return gr, nil
}

func (s *Service) MembersList(userId, groupId int) ([]GroupUserList, error) {
	users := []GroupUserList{}

	row, err := db.Statements["getMembers"].Query(groupId)
	if err != nil {
		fmt.Println(err.Error())
		return users, err
	}

	for row.Next() {
		members := GroupUserList{}
		err := row.Scan(&members.Id, &members.Username)
		if err != nil {
			fmt.Println(err.Error())
			return users, err
		}
		users = append(users, members)
	}
	return users, nil
}

func (s *Service) GroupInvite(senderId, groupId, targetId int) error {
	id := 0
	err := db.Statements["groupExistsAndIsMember"].QueryRow(groupId, senderId).Scan(&id)
	if err != nil {
		return err
	}

	isMember, err := isMember(targetId, groupId)
	if err != nil {
		return err
	}
	if isMember {
		return errors.New("user is already a member")
	}

	res, err := db.Statements["groupNotification"].Exec(senderId, targetId, "invite", groupId)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			return errors.New("user has already been invited")

		}
		fmt.Println(err.Error())
		return err
	}

	notifId, err := res.LastInsertId()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	groupName, username := getNames(groupId, senderId)
	data := ws.GroupNotification{Id: int(notifId), GroupId: groupId, Title: groupName, From: senderId, Username: username, Type: "invite", Seen: false}
	ws.SendNotification(data, targetId)

	return nil
}

func (s *Service) GRequest(requesterId, groupId int) error {
	isMember, err := isMember(requesterId, groupId)
	if err != nil {
		return err
	}
	if isMember {
		return errors.New("user is already a member")
	}

	creator := 0
	err = db.Statements["getGroupCreator"].QueryRow(groupId).Scan(&creator)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			errors.New("group does not exist")
		}
	}

	res, err := db.Statements["groupNotification"].Exec(requesterId, creator, "request", groupId)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			errors.New("user already has a pending request")
		}
		fmt.Println(err.Error())
		return err
	}

	notifId, err := res.LastInsertId()
	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	groupName, username := getNames(groupId, requesterId)
	data := ws.GroupNotification{Id: int(notifId), GroupId: groupId, Title: groupName, From: requesterId, Username: username, Type: "request", Seen: false}
	fmt.Printf("%v", data)

	ws.SendNotification(data, creator)

	return nil
}

func (s *Service) GPending(id, groupId int) (int, error) {
	sender := 0
	err := db.Statements["groupPending"].QueryRow(id, groupId).Scan(&sender)
	if err != nil {
		if err != sql.ErrNoRows {
			fmt.Println(err.Error())
			return 0, err
		}
	}

	return sender, nil
}

func (s *Service) GroupsAll(userId int) ([]GetAllGroups, error) {
	GroupList := []GetAllGroups{}

	rows, err := db.Statements["getAllGroupsList"].Query()
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		c := GetAllGroups{}
		err = rows.Scan(&c.Id, &c.Title)
		if err != nil {
			fmt.Println(err)
			return nil, err
		}
		GroupList = append(GroupList, c)
	}

	return GroupList, nil
}
func (s *Service) Invitables(userId, groupId int) ([]ShortUser, error) {
	invitables := []ShortUser{}

	rows, err := db.Statements["groupInvitables"].Query(groupId)
	if err != nil {
		fmt.Println(err.Error())
		return invitables, err
	}
	defer rows.Close()

	isMember, err := isMember(userId, groupId)
	if err != nil {
		fmt.Println(err.Error())
		return invitables, err
	}
	if !isMember {
		return invitables, errors.New("user not a member")
	}

	for rows.Next() {
		i := ShortUser{}
		err := rows.Scan(&i.Id, &i.Username)
		if err != nil {
			fmt.Println(err.Error())
			return invitables, err
		}
		invitables = append(invitables, i)
	}

	return invitables, nil
}

func getNames(groupId, userId int) (string, string) {
	groupName := ""
	if err := db.Statements["getGroupName"].QueryRow(groupId).Scan(&groupName); err != nil {
		fmt.Println(err.Error())
	}
	username := ""
	if err := db.Statements["getUsername"].QueryRow(userId).Scan(&username); err != nil {
		fmt.Println(err.Error())
	}
	return groupName, username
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
