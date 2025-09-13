package app

import (
	"backend-microservice/pkg/post"
	"backend-microservice/pkg/utils"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func (a *App) NewPost(w http.ResponseWriter, r *http.Request) {
	var (
		post = post.Post{}
		err  error
	)

	post.AuthorID, err = utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	http.MaxBytesReader(w, r.Body, int64(2*1024))
	if err = r.ParseMultipartForm(2 * 1024); err != nil {
		http.Error(w, "error parsing form", 500)
		return
	}

	if err = parsePostFields(&post, r); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	img, imgHeader, err := r.FormFile("image")
	if err != nil {
		if err.Error() != "http: no such file" {
			http.Error(w, "invalid image field sent", 404)
			return
		}
	}

	postId, err := a.postService.Create(post, img, imgHeader)
	if err != nil {
		http.Error(w, err.Error(), 404)
		return
	}

	resp, err := a.postService.GetPost(postId)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	utils.WriteResponse(w, resp)
}

func parsePostFields(p *post.Post, r *http.Request) (err error) {
	p.ParentID, err = strconv.Atoi(r.PostFormValue("parent"))
	if err != nil {
		return errors.New("error: parent ID")
	}
	p.Text = r.PostFormValue("text")
	p.Visibility = r.PostFormValue("visibility")
	p.GroupID, err = strconv.Atoi(r.PostFormValue("group"))
	if err != nil {
		return errors.New("error: group ID")
	}
	p.Access = strings.Split(r.PostFormValue("access"), ",")
	for i := 0; i < len(p.Access); i++ {
		p.Access[i] = strings.TrimSpace(p.Access[i])
	}
	return
}

func (a *App) Posts(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	var data post.PostsRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&data); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	posts, err := a.postService.GetPosts(userID, data.ParentID, data.GroupID, data.Ascending)
	if err != nil {
		http.Error(w, err.Error(), 500)
		fmt.Println(err)
		return
	}

	utils.WriteResponse(w, posts)
}
