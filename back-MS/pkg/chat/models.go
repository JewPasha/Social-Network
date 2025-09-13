package chat

import "time"

type Chat struct {
	Type   string `json:"type"`
	Name   string `json:"name"`
	Id     int    `json:"id"`
	Seen   bool   `json:"seen"`
	Online bool   `json:"online"`
}

type GetMessages struct {
	Type  string `json:"type"`
	ID    int    `json:"id"`
	Start int    `json:"start"`
	Limit int    `json:"limit"`
}

type Message struct {
	Time     time.Time `json:"time"`
	SenderID int       `json:"senderId"`
	Sender   string    `json:"sender"`
	Message  string    `json:"message"`
	Id       int       `json:"id"`
}

type ChatMessage struct {
	Type         string    `json:"type"`
	Id           int       `json:"id"`
	Sender       int       `json:"fromID"`
	Receiver     int       `json:"toID"`
	SenderName   string    `json:"from"`
	ReceiverName string    `json:"to"`
	Time         time.Time `json:"time"`
	Message      string    `json:"message"`
}

type Messages struct {
	Messages []Message `json:"messages"`
}

type GroupUserList struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
}

type NewMessageRequest struct {
	Type    string `json:"type"`
	ID      int    `json:"id"`
	Message string `json:"message"`
}
