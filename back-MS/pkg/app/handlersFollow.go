package app

import (
	"backend-microservice/pkg/db"
	"backend-microservice/pkg/utils"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func (a *App) FollowRequestStatus(w http.ResponseWriter, r *http.Request) {
	userId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}
	targetId := map[string]int{"userID": 0}
	code, str := utils.JsonDecoder(w, r, &targetId)
	if code != 200 {
		http.Error(w, str, code)
		return
	}

	isPending, err := a.followService.FollowRequestPending(userId, targetId["userID"])
	if err != nil {

		http.Error(w, "Error", 400)
		return
	}

	utils.WriteResponse(w, isPending)
}

func (a *App) FollowRequest(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	var data struct {
		TargetID int `json:"userID"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&data); err != nil {
		http.Error(w, "error", 500)
		return
	}

	if utils.IsPublic(data.TargetID) {
		if _, err := db.Statements["addFollower"].Exec(userID, data.TargetID); err != nil {
			log.Printf("Error while adding follower: %s", err)
			http.Error(w, "Already following user", 400)
			return
		}
		db.Statements["addChatStatus"].Exec(data.TargetID, userID)
		db.Statements["addChatStatus"].Exec(userID, data.TargetID)

		utils.WriteResponse(w, map[string]string{"message": "following user successfully"})
		return

	} else if err = a.followService.AddFollowRequest(userID, data.TargetID); err != nil {
		http.Error(w, "Error", 400)
		return
	}

	utils.WriteResponse(w, map[string]string{"message": "request successfully sent"})
}

func (a *App) UnfollowRequest(w http.ResponseWriter, r *http.Request) {
	userId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	var data struct {
		TargetID int `json:"userID"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&data); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if _, err := db.Statements["unfollow"].Exec(userId, data.TargetID); err != nil {
		log.Printf("Error while unfollowing: %s", err)
		http.Error(w, "Not following user", 400)
		return
	}

	utils.WriteResponse(w, "successful unfollow")
}

func (a *App) FollowResponse(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	var data struct {
		SenderID int `json:"userID"`
		Accept   int `json:"accept"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&data); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	switch data.Accept {
	case 1:
		if err = a.followService.RespondToRequest(userID, data.SenderID, true); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		utils.WriteResponse(w, map[string]string{"message": "request successfully confirmed"})
	case 0:
		if err = a.followService.RespondToRequest(userID, data.SenderID, false); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		utils.WriteResponse(w, map[string]string{"message": "request successfully declined"})
	default:
		http.Error(w, "bad request: invalid input", http.StatusBadRequest)
	}
}
