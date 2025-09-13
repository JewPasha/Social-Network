package app

import (
	"backend-microservice/pkg/chat"
	"backend-microservice/pkg/utils"
	"fmt"
	"net/http"
)

func (a *App) GetChatLists(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	chats, err := a.chatService.All(userID)
	if err != nil {

		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, chats)
}

func (a *App) GetMessages(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}
	var data chat.GetMessages
	code, _ := utils.JsonDecoder(w, r, &data)
	if code != 200 {
		return
	}

	if data.Type != "private" {
		if access, err := a.chatService.HasChatAccess(userID, data.Type, data.ID); !access {
			http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
			return
		}
	}

	messages, err := a.chatService.GetChatMessages(userID, data.Type, data.ID, data.Start, data.Limit)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, messages)
}

func (a *App) NewMessage(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	var data chat.NewMessageRequest
	code, _ := utils.JsonDecoder(w, r, &data)
	if code != 200 {
		return
	}

	if access, err := a.chatService.HasChatAccess(userID, data.Type, data.ID); !access {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	if err := a.chatService.AddChatMessage(userID, data.Type, data.ID, data.Message); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, map[string]string{"message": "message sent"})

}

func (a *App) ChatSeenStatus(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	var data struct {
		SenderId int    `json:"sender"`
		Type     string `json:"type"`
	}
	code, _ := utils.JsonDecoder(w, r, &data)
	if code != 200 {
		return
	}

	if err := a.chatService.UpdateChatStatus(data.SenderId, userID, true, data.Type); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, map[string]string{"message": "status updated"})
}
