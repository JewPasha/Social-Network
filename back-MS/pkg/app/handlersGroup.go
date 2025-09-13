package app

import (
	"backend-microservice/pkg/group"
	"backend-microservice/pkg/utils"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func (a *App) Create(w http.ResponseWriter, r *http.Request) {
	id, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	g := group.Group{}
	g.Creator = id

	if err := parseForm(w, r); err != nil {
		http.Error(w, err.Error(), 404)
	}

	parseGroupTextFields(&g, r)

	img, imgHeader, err := r.FormFile("image")
	if err != nil {
		if err.Error() != "http: no such file" {
			http.Error(w, "invalid image field sent", 404)
			return
		}
	}

	if err := a.groupService.GCreate(g, img, imgHeader); err != nil {
		http.Error(w, err.Error(), 404)
		return
	}

	utils.WriteResponse(w, g)
}

func (a *App) Info(w http.ResponseWriter, r *http.Request) {
	userId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	groupId, err := strconv.Atoi(strings.Split(r.URL.Path, "/")[4])
	if err != nil {
		http.Error(w, "server error", 500)
	}

	group, err := a.groupService.GInfo(userId, groupId)
	if err != nil {
		if err.Error() == "group does not exist" {
			http.Error(w, err.Error(), 404)
			return
		}
		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, group)
}

func (a *App) Members(w http.ResponseWriter, r *http.Request) {
	uId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	gId, err := strconv.Atoi(strings.Split(r.URL.Path, "/")[4])
	if err != nil {
		http.Error(w, "server error", 500)
	}

	members, err := a.groupService.MembersList(uId, gId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
	}
	utils.WriteResponse(w, members)
}

func (a *App) Request(w http.ResponseWriter, r *http.Request) {
	requesterId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	groupId, err := strconv.Atoi(strings.Split(r.URL.Path, "/")[4])
	if err != nil {
		http.Error(w, "server error", 500)
	}

	err = a.groupService.GRequest(requesterId, groupId)
	if err != nil {

		http.Error(w, "Error", 500)
		return
	}

	utils.WriteResponse(w, "successful request")
}

func (a *App) Pending(w http.ResponseWriter, r *http.Request) {
	id, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	groupId, err := strconv.Atoi(strings.Split(r.URL.Path, "/")[4])
	if err != nil {
		http.Error(w, "server error", 500)
	}

	sender, err := a.groupService.GPending(id, groupId)
	if err != nil {
		http.Error(w, "Error", 500)
		return
	}

	utils.WriteResponse(w, map[string]int{"sender": sender})
}

func (a *App) AllGroups(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	groupList, err := a.groupService.GroupsAll(userID)
	if err != nil {

		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, groupList)

}

func (a *App) Invite(w http.ResponseWriter, r *http.Request) {
	senderId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	groupId, err := strconv.Atoi(strings.Split(r.URL.Path, "/")[4])
	if err != nil {
		http.Error(w, "server error", 500)
	}

	id := make(map[string]int, 1)
	code, errStr := utils.JsonDecoder(w, r, &id)
	if code != 200 {
		http.Error(w, errStr, code)
		return
	}

	fmt.Print(id["id"])

	err = a.groupService.GroupInvite(senderId, groupId, id["id"])
	if err != nil {
		http.Error(w, "error", 400)
		return
	}

	utils.WriteResponse(w, "successful invite")
}

func (a *App) InvitablesList(w http.ResponseWriter, r *http.Request) {
	userId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	groupId, err := strconv.Atoi(strings.Split(r.URL.Path, "/")[4])
	if err != nil {
		http.Error(w, "server error", 500)
	}

	invitables, err := a.groupService.Invitables(userId, groupId)
	if err != nil {
		http.Error(w, "error", 400)
		return
	}

	utils.WriteResponse(w, invitables)
}

func parseForm(w http.ResponseWriter, r *http.Request) error {
	http.MaxBytesReader(w, r.Body, int64(2*1024))
	if err := r.ParseMultipartForm(2 * 1024); err != nil {
		return errors.New("error parsing form")
	}
	return nil
}

func parseGroupTextFields(g *group.Group, r *http.Request) {
	g.Title = r.PostFormValue("title")
	g.Description = r.PostFormValue("description")
}
