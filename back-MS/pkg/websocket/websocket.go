package websocket

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"backend-microservice/pkg/utils"

	"github.com/gorilla/websocket"
)

var (
	Clients  = &sync.Map{}
	upgrader = websocket.Upgrader{
		ReadBufferSize:  250,
		WriteBufferSize: 250,
	}
)

func ServeWS(w http.ResponseWriter, r *http.Request) {
	// Needed if backend is on a different port/host
	w.Header().Set("Access-Control-Allow-Origin", "*")

	userId, err := utils.CheckSession(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	fmt.Printf("Opening a websocket connection for user %v", userId)
	fmt.Println()

	upgrader.CheckOrigin = func(r *http.Request) bool { return true }
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	SendOnlineStatus(userId, true)

	Clients.Store(userId, conn)
	monitor(userId, conn)
}

func monitor(userId int, conn *websocket.Conn) {
	defer func() {
		fmt.Printf("closing the monitoring routine for user %v", userId)
		SendOnlineStatus(userId, false)
		Clients.Delete(conn)
		conn.Close()
	}()

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				fmt.Printf("unexpected close of connection for user %v: %s", userId, err)
			}
			fmt.Printf("websocket connection closed for user %v", userId)
			break
		}
	}
}

func writeJSON(data interface{}, conn *websocket.Conn, userId int) {
	if err := conn.WriteJSON(data); err != nil {
		fmt.Printf("could not send notification: %s", err.Error())
		fmt.Printf("closing ws channel for user, %v", userId)
		conn.Close()
		Clients.Delete(userId)
		return
	}
}

func SendOnlineStatus(userId int, online bool) {
	contacts := []utils.UserListEntry{}
	followers, err := utils.GetFollowers(userId)
	if err != nil {
		fmt.Println("error fetching contacts in new WS connection")
	}
	contacts = append(contacts, followers...)

	followees, err := utils.GetFollowees(userId)
	if err != nil {
		fmt.Println("error fetching contacts in new Ws connection")
	}

	for _, followee := range followees {
		alreadyHas := false
		for _, contact := range contacts {
			if followee.ID == contact.ID {
				alreadyHas = true
				break
			}
		}
		if !alreadyHas {
			contacts = append(contacts, followee)
		}
	}

	for _, contact := range contacts {
		SendNotification(OnlineNotification{Type: "onlineStatus", Online: online, Id: userId}, contact.ID)
	}
}
