package events

import "time"

type Event struct {
	Id          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Creator     int       `json:"creator"`
	Date        string    `json:"date"`
	Group       int       `json:"group"`
	CreatedAt   time.Time `json:"createdAt"`
}

type EventAttendent struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
	Status   bool   `json:"status"`
}

type EventWithStatus struct {
	Event
	Status EventGoingStatus `json:"status"`
}
type EventGoingStatus int

const (
	NotGoing     EventGoingStatus = 0
	Going        EventGoingStatus = 1
	UnknownGoing EventGoingStatus = 2
)

type IStatusChange struct {
	GroupId int  `json:"groupId"`
	EventId int  `json:"eventId"`
	Status  bool `json:"status"`
}
