package app

import (
	"backend-microservice/pkg/notification"
	"backend-microservice/pkg/utils"
	"fmt"
	"net/http"
)

func (a *App) GetNotifications(w http.ResponseWriter, r *http.Request) {
	userId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	notifications, err := a.notificationService.Get(userId)
	if err != nil {
		http.Error(w, "error", 500)
	}

	utils.WriteResponse(w, notifications)
}

func (a *App) MarkNotificationsSeen(w http.ResponseWriter, r *http.Request) {
	userId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}
	err = a.notificationService.MarkSeen(userId)
	if err != nil {

		http.Error(w, "error", 400)
		return
	}
	utils.WriteResponse(w, true)
}

func (a *App) NotificationResponse(w http.ResponseWriter, r *http.Request) {
	userId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	n := notification.NotificationResponse{}
	code, errStr := utils.JsonDecoder(w, r, &n)
	if code != 200 {
		http.Error(w, errStr, code)
		return
	}
	n.Receiver = userId

	if err := a.notificationService.Respond(n); err != nil {

		http.Error(w, "error", 400)
		return
	}

	utils.WriteResponse(w, "successful response")
}

func (a *App) UnseenNotifications(w http.ResponseWriter, r *http.Request) {
	userId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	num, err := a.notificationService.Unseen(userId)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, map[string]int{"unseen": num})
}
