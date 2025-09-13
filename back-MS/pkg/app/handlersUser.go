package app

import (
	"backend-microservice/pkg/db"
	"backend-microservice/pkg/user"
	"backend-microservice/pkg/utils"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

func (a *App) Login(w http.ResponseWriter, r *http.Request) {

	creds := user.LoginData{}

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	err := dec.Decode(&creds)
	if err != nil {
		http.Error(w, "error parsing json", 404)
		return
	}

	id, err := a.userService.Login(creds)
	if err != nil {
		if err.Error() == "wrong password" || err.Error() == "wrong email or username" {
			http.Error(w, err.Error(), 404)
			return
		} else {
			http.Error(w, "error while processing user", 500)
			return
		}
	}

	cookie, err := a.userService.NewSession(id)
	if err != nil {
		log.Println(err)
		http.Error(w, "could not create a new session", 500)
		return
	}
	intId, _ := strconv.Atoi(id)

	user, err := utils.GetUserByID(intId)
	if err != nil {
		fmt.Println(err)
	}

	//setOnlineStatus(id, 1)
	http.SetCookie(w, cookie)
	utils.WriteResponse(w, map[string]string{"id": id, "userName": user})
}

func (a *App) Register(w http.ResponseWriter, r *http.Request) {
	u := user.User{}

	http.MaxBytesReader(w, r.Body, int64(2<<(10*2)))

	err := r.ParseMultipartForm(2 << (10 * 2))
	if err != nil {
		http.Error(w, "error parsing form", 500)
		return
	}
	fmt.Println("siin 1")

	parseRegisterTextFields(&u, r)

	img, imgHeader, err := r.FormFile("image")
	if err != nil {
		if err.Error() != "http: no such file" {
			http.Error(w, "invalid image field sent", 400)
			return
		}
	}

	id, err := a.userService.Register(u, img, imgHeader, r.PostFormValue("birthday"))
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	cookie, err := a.userService.NewSession(id)
	if err != nil {
		http.Error(w, "registered user, but could not create a new session: ", 500)
		return
	}
	intId, _ := strconv.Atoi(id)

	user, err := utils.GetUserByID(intId)
	if err != nil {
		fmt.Println(err)
	}

	http.SetCookie(w, cookie)
	utils.WriteResponse(w, map[string]string{"id": id, "userName": user})
}

func parseRegisterTextFields(u *user.User, r *http.Request) {
	u.Email = r.PostFormValue("email")
	u.Username = r.PostFormValue("username")
	u.Password = r.PostFormValue("password")
	u.FirstName = r.PostFormValue("firstName")
	u.LastName = r.PostFormValue("lastName")
	u.Nickname = r.PostFormValue("nickname")
	u.AboutMe = r.PostFormValue("aboutMe")
}

func (a *App) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err != nil {
		http.Error(w, "no cookie", 404)
		return
	}

	userId := 0
	if err := db.Statements["getSessionUserID"].QueryRow(cookie.Value).Scan(&userId); err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "No valid session for given cookie", http.StatusUnauthorized)
		}

		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	//id := strconv.Itoa(userId)
	//setOnlineStatus(id, 0)

	res, err := db.Statements["deleteSession"].Exec(cookie.Value)
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}

	num, err := res.RowsAffected()
	if err != nil {
		http.Error(w, "database error", 500)
		return
	}

	if num == 0 {
		http.Error(w, "user had no active session", 404)
		return
	}

	utils.WriteResponse(w, map[string]string{"message": "logout successful"})
}

func (a *App) SessionStatus(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err != nil {
		http.Error(w, "no session", http.StatusUnauthorized)
		return
	}

	res, err := db.Statements["updateSession"].Exec(time.Now().Add(time.Hour*24), cookie.Value, time.Now().Unix())
	if err != nil {

		http.Error(w, "database error", http.StatusInternalServerError)

		return
	}

	rows, err := res.RowsAffected()
	if err != nil {

		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	if rows == 0 {
		http.Error(w, "No valid session for given cookie", http.StatusUnauthorized)
		return
	}

	userId := 0
	if err := db.Statements["getSessionUserID"].QueryRow(cookie.Value).Scan(&userId); err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "No valid session for given cookie", http.StatusUnauthorized)
		}

		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	user, err := utils.GetUserByID(userId)
	if err != nil {
		user = ""
		fmt.Println(err)
	}
	t := strconv.Itoa(userId)
	utils.WriteResponse(w, map[string]string{"id": t, "userName": user})
}

func (a *App) AllUsers(w http.ResponseWriter, r *http.Request) {
	userID, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, fmt.Sprintf("unauthorized: %s", err), http.StatusUnauthorized)
		return
	}

	userList, err := a.userService.UsersAll(userID)
	if err != nil {

		http.Error(w, err.Error(), 500)
		return
	}

	utils.WriteResponse(w, userList)

}
