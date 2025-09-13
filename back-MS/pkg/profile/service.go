package profile

import (
	"backend-microservice/pkg/db"
	"database/sql"
	"errors"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) GetProfile(profileID int, haveAccess bool) (interface{}, error) {
	switch haveAccess {
	case true:
		var info ProfilePublic
		if err := db.Statements["getProfile"].QueryRow(profileID).Scan(&info.Email, &info.Username, &info.Birthday, &info.FirstName, &info.LastName, &info.Nickname, &info.AboutMe, &info.ImagePath, &info.Public); err != nil {
			return nil, errors.New("failed to get data")
		}
		info.ID = profileID
		return info, nil
	case false:
		var info ProfileRestricted
		if err := db.Statements["getProfileRestricted"].QueryRow(profileID).Scan(&info.Username, &info.ImagePath, &info.Public); err != nil {
			return nil, errors.New("failed to get data")
		}
		info.ID = profileID
		return info, nil
	}
	return nil, errors.New("failed to get data")
}
