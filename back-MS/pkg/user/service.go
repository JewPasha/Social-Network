package user

import (
	"backend-microservice/pkg/db"
	"backend-microservice/pkg/utils"
	"database/sql"
	"errors"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"
	"time"

	uuid "github.com/satori/go.uuid"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) Register(u User, img multipart.File, imgHeader *multipart.FileHeader, birthday string) (id string, err error) {

	err = u.Validate()
	if err != nil {
		return
	}

	u.Birthday, err = time.Parse(time.RFC3339, birthday)
	if err != nil {
		err = errors.New("invalid birthday")
		return
	}

	if u.Birthday.After(time.Now()) {
		err = errors.New("birthday cannot be in the future")
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	u.Password = string(hash)

	id, err = RegisterToDb(u)
	if err != nil {
		return
	}

	if img != nil {
		err = utils.SaveImage(s.db, img, imgHeader, id, "user")
		if err != nil {
			_, dberr := db.Statements["deleteUser"].Exec(id)
			if dberr != nil {
				log.Println(dberr)
			}
		}
	}
	return
}

func (s *Service) NewSession(id string) (*http.Cookie, error) {
	sessionToken := uuid.NewV4().String()
	idInt, _ := strconv.Atoi(id)
	_, err := db.Statements["newSession"].Exec(idInt, sessionToken, time.Now().Add(time.Hour*24))
	if err != nil {
		log.Printf("creating a new session for user %s failed: %s", id, err)
		return nil, errors.New("database error")
	}
	cookie := http.Cookie{Name: "session", Value: sessionToken, Path: "/", Expires: time.Now().Add(time.Hour * 24)}

	return &cookie, nil
}

func (s *Service) Login(data LoginData) (string, error) {
	id := 0
	hash := ""
	err := db.Statements["loginCheck"].QueryRow(data.Credentials).Scan(&id, &hash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", errors.New("wrong email or username")
		}
		log.Println(err)
		return "", errors.New("database error")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(data.Password)); err != nil {
		return "", errors.New("wrong password")
	}

	return strconv.Itoa(id), nil
}

func (s *Service) UsersAll(userId int) ([]GetAllUsers, error) {
	UserList := []GetAllUsers{}

	rows, err := db.Statements["getUsersAll"].Query(userId)
	if err != nil {

		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		c := GetAllUsers{}
		err = rows.Scan(&c.Id, &c.UserName, &c.Public)
		if err != nil {
			return nil, err
		}
		UserList = append(UserList, c)
	}

	return UserList, nil
}
