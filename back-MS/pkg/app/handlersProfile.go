package app

import (
	"backend-microservice/pkg/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
)

type ProfilePostsRequest struct {
	ProfileID int `json:"user_id"`
}

func (a *App) Profile(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	reg := regexp.MustCompile(`^/api/profile/info/(?P<ID>\d+)$`)
	matches := reg.FindStringSubmatch(r.URL.Path)
	if len(matches) == 0 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	profileID, _ := strconv.Atoi(matches[reg.SubexpIndex("ID")])
	var hasAccess bool = utils.IsFollower(userID, profileID) || utils.IsPublic(profileID) || profileID == userID

	info, err := a.profileService.GetProfile(profileID, hasAccess)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, info)

}

func (a *App) PublicStatus(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	var data struct {
		Public int `json:"public"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&data); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if err = utils.ProfilePublic(userID, data.Public); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, map[string]int{"Public": data.Public})

}

func (a *App) IsfollowerStatus(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}
	var data struct {
		ProfileID int `json:"user_id"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&data); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	var status int
	if utils.IsFollower(userID, data.ProfileID) {
		status = 1
	} else {
		status = 0
	}
	utils.WriteResponse(w, map[string]int{"status": status})

}

func (a *App) IsFollowing(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	var data ProfilePostsRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&data); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if !utils.IsFollower(userID, data.ProfileID) && !utils.IsPublic(data.ProfileID) && data.ProfileID != userID {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	followees, err := utils.GetFollowees(data.ProfileID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, map[string][]utils.UserListEntry{"followees": followees})

}

func (a *App) IsFollowedBy(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	var data ProfilePostsRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&data); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if !utils.IsFollower(userID, data.ProfileID) && !utils.IsPublic(data.ProfileID) && data.ProfileID != userID {
		http.Error(w, "unauthorized: could not confirm following", http.StatusUnauthorized)
		return
	}

	followers, err := utils.GetFollowers(data.ProfileID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, map[string][]utils.UserListEntry{"followers": followers})
}

func (a *App) ProfilePosts(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	var data ProfilePostsRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&data); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if !utils.IsFollower(userID, data.ProfileID) && !utils.IsPublic(data.ProfileID) && data.ProfileID != userID {
		http.Error(w, "unauthorized: could not confirm following", http.StatusUnauthorized)
		return
	}

	posts, err := a.postService.GetUserPosts(userID, data.ProfileID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, posts)
}
