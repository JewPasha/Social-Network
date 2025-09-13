package app

import (
	"backend-microservice/pkg/chat"
	"backend-microservice/pkg/db"
	"backend-microservice/pkg/events"
	"backend-microservice/pkg/follow"
	"backend-microservice/pkg/group"
	"backend-microservice/pkg/notification"
	"backend-microservice/pkg/post"
	"backend-microservice/pkg/profile"
	"backend-microservice/pkg/user"
	ws "backend-microservice/pkg/websocket"
	"database/sql"
	"fmt"
	"net/http"
)

type App struct {
	db                  *sql.DB
	router              *http.ServeMux
	userService         *user.Service
	profileService      *profile.Service
	followService       *follow.Service
	postService         *post.Service
	notificationService *notification.Service
	groupService        *group.Service
	eventService        *events.Service
	chatService         *chat.Service
}

func (a *App) Run(port int) error {
	//DB initialisation and connection
	a.db = db.InitDB()

	a.router = http.NewServeMux()

	//user endpoints
	a.router.HandleFunc("/api/register", a.Register)
	a.router.HandleFunc("/api/login", a.Login)
	a.router.HandleFunc("/api/logout", a.Logout)
	a.router.HandleFunc("/api/session", a.SessionStatus)
	a.router.HandleFunc("/api/allusers", a.AllUsers)

	// profile endpoints
	a.router.HandleFunc("/api/profile/info/", a.Profile)
	a.router.HandleFunc("/api/profile/status", a.PublicStatus)
	a.router.HandleFunc("/api/profile/isfollower", a.IsfollowerStatus)
	a.router.HandleFunc("/api/profile/following", a.IsFollowing)
	a.router.HandleFunc("/api/profile/followers", a.IsFollowedBy)
	a.router.HandleFunc("/api/profile/posts", a.ProfilePosts)

	//follow endpoints
	a.router.HandleFunc("/api/follow/pending", a.FollowRequestStatus)
	a.router.HandleFunc("/api/follow/request", a.FollowRequest)
	a.router.HandleFunc("/api/follow/unfollow", a.UnfollowRequest)
	a.router.HandleFunc("/api/follow/response", a.FollowResponse)

	//post endpoints
	a.router.HandleFunc("/api/post/new", a.NewPost)
	a.router.HandleFunc("/api/posts", a.Posts)

	//notification endpoints
	a.router.HandleFunc("/api/notifications", a.GetNotifications)
	a.router.HandleFunc("/api/notifications/respond", a.NotificationResponse)
	a.router.HandleFunc("/api/notifications/unseen", a.UnseenNotifications)
	a.router.HandleFunc("/api/notifications/setseen", a.MarkNotificationsSeen)

	//event endpoint
	a.router.HandleFunc("/api/groups/events/new", a.NewGroupEvent)
	a.router.HandleFunc("/api/groups/events/", a.GetGroupEvents)
	a.router.HandleFunc("/api/groups/events/status/change", a.EventStatusChange)

	//group endpoints
	a.router.HandleFunc("/api/groups/new", a.Create)
	a.router.HandleFunc("/api/grouplist", a.AllGroups)
	a.router.HandleFunc("/api/groups/info/", a.Info)
	a.router.HandleFunc("/api/groups/members/", a.Members)
	a.router.HandleFunc("/api/groups/request/", a.Request)
	a.router.HandleFunc("/api/groups/pending/", a.Pending)
	a.router.HandleFunc("/api/groups/invite/", a.Invite)
	a.router.HandleFunc("/api/groups/invitables/", a.InvitablesList)

	//chat endpoints
	a.router.HandleFunc("/api/chatlists", a.GetChatLists)
	a.router.HandleFunc("/api/chat/getmessages", a.GetMessages)
	a.router.HandleFunc("/api/chat/send", a.NewMessage)
	a.router.HandleFunc("/api/chat/seen", a.ChatSeenStatus)

	// websocket endpoints
	a.router.HandleFunc("/api/ws", ws.ServeWS)

	a.userService = user.NewService(a.db)
	a.profileService = profile.NewService(a.db)
	a.followService = follow.NewService(a.db)
	a.postService = post.NewService(a.db)
	a.notificationService = notification.NewService(a.db)
	a.groupService = group.NewService(a.db)
	a.eventService = events.NewService(a.db)
	a.chatService = chat.NewService(a.db)

	fmt.Println("Starting the application at port:", port)
	return http.ListenAndServe(fmt.Sprintf(":%d", port), Cors(a.router))
}
