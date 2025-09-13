package app

import (
	"backend-microservice/pkg/events"
	"backend-microservice/pkg/utils"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func (a *App) NewGroupEvent(w http.ResponseWriter, r *http.Request) {
	userId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	event := events.Event{}
	code, _ := utils.JsonDecoder(w, r, &event)
	if code != 200 {
		return
	}
	event.Creator = userId
	if err := a.eventService.NewEvent(event); err != nil {
		http.Error(w, "error events", 400)
		return
	}

	utils.WriteResponse(w, event)
}

func (a *App) GetGroupEvents(w http.ResponseWriter, r *http.Request) {
	userId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	groupId, err := strconv.Atoi(strings.Split(r.URL.Path, "/")[4])
	if err != nil {
		http.Error(w, "server error", 500)
	}
	events, err := a.eventService.GetEvents(userId, groupId)
	if err != nil {

		switch err.Error() {
		case "group does not exist":
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		case "user is not a member":
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		default:
			http.Error(w, err.Error(), 500)
			return
		}
	}

	utils.WriteResponse(w, events)
}

func (a *App) EventStatusChange(w http.ResponseWriter, r *http.Request) {
	userId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	statusMessage := events.IStatusChange{}
	code, errStr := utils.JsonDecoder(w, r, &statusMessage)
	if code != 200 {
		http.Error(w, errStr, code)
	}
	fmt.Println(statusMessage)
	fmt.Println(userId)
	err = a.eventService.ChangeStatus(userId, statusMessage.GroupId, statusMessage.EventId, statusMessage.Status)
	if err != nil {
		http.Error(w, "error events", 400)
		return
	}

	utils.WriteResponse(w, "status updated successfully")
}
