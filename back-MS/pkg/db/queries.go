package db

var Queries = map[string]string{
	// SINGLE USER HANDLING
	"registerUser": `INSERT INTO user
					(email, username, password, first_name, last_name, birthday, nickname, info, image_path, public)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
	"deleteUser":           `DELETE FROM user WHERE id = ?`,
	"loginCheck":           "SELECT id, password FROM user WHERE (username=$1 OR email =$1)",
	"getUserID":            `SELECT id FROM user WHERE username=?`,
	"getProfile":           `SELECT email, username, birthday, first_name, last_name, nickname, info, image_path, public FROM user WHERE id = ?`,
	"getProfileRestricted": `SELECT username, image_path, public FROM user WHERE id = ?`,
	"checkPublic":          `SELECT public FROM user WHERE id = ?`,
	"getUsername":          `SELECT username FROM user WHERE id=?`,
	"changePublic":         `UPDATE user SET public=? WHERE id=?`,
	"getUsersAll":          `SELECT id, username, public FROM user WHERE id !=$1 ORDER BY username`,

	// SESSIONS
	"newSession":       "INSERT OR REPLACE INTO session (id, token, expiry) VALUES ($1, $2, $3)",
	"updateSession":    "UPDATE session SET expiry=$1 WHERE (token=$2 AND expiry > $3)",
	"deleteSession":    "DELETE FROM session WHERE token=$1",
	"getSessionUserID": `SELECT id FROM session WHERE token=?`,

	// POSTS
	"newPost":     `INSERT INTO post (parent_id, author, text, visibility, created_at, group_id) VALUES (?, ?, ?, ?, ?, ?)`,
	"addSelected": `INSERT INTO selected (post_id, user_id) VALUES (?, ?)`,
	"isSelected":  `SELECT * FROM selected WHERE post_id = ? AND user_id = ?`,
	"deletePost":  `DELETE FROM post WHERE id=?`,
	"getPostById": `SELECT post.id, parent_id, author, text, post.image_path, visibility, created_at, username
					FROM post
					INNER JOIN user ON user.id = author
					WHERE post.id=$1`,
	"getPosts": `SELECT post.id, parent_id, author, text, post.image_path, visibility, created_at, username,
				EXISTS (
				SELECT child.id from post AS child WHERE child.parent_id = post.id LIMIT 1
				) as children
 				FROM post
 				INNER JOIN user ON user.id = author
 				WHERE parent_id = @parentID AND group_id = @groupID
 				AND 
				CASE WHEN :ascending = true
				THEN post.id > @start
				ELSE
				CASE WHEN @start = 0
				THEN
				post.id != 0
				ELSE
				post.id < @start
				END
				END
				ORDER BY 
	 			CASE WHEN :ascending = true THEN created_at END ASC,
				CASE WHEN :ascending = false THEN created_at END DESC
 				LIMIT @limit`,
	"getUserPosts": `SELECT post.id, parent_id, author, text, post.image_path, visibility, created_at, username,
					EXISTS (
					SELECT child.id from post AS child WHERE child.parent_id = post.id LIMIT 1
					) as children
 					FROM post 
 					INNER JOIN user ON user.id = author
 					WHERE parent_id = 0 AND group_id = 0 AND author = $1
 					ORDER BY created_at DESC
 					`,
	// GROUPS
	"getGroupName":     "SELECT title FROM groups where id=?",
	"getAllGroups":     "SELECT * FROM groups",
	"getAllGroupsList": "SELECT id, title FROM groups ORDER BY title",
	"getUserGroups": `SELECT * FROM groups
  					WHERE id 
  					IN (SELECT group_id FROM group_members WHERE user_id=?)`,
	"createGroup":       "INSERT INTO groups (title, description, creator) VALUES ($1, $2, $3)",
	"deleteGroup":       "DELETE FROM groups WHERE id=?",
	"getGroupImagePath": "SELECT image_path FROM groups WHERE id=?",
	"getGroupInfo":      "SELECT * from groups WHERE id=?",
	"groupExists":       "SELECT id from groups WHERE id=?",
	"isMember":          "Select group_id from group_members WHERE user_id=$1 AND group_id=$2",
	"groupExistsAndIsMember": `SELECT 1 FROM groups g
		   INNER JOIN group_members gm on g.id=gm.group_id
		   WHERE g.id=$1 AND gm.user_id=$2`,
	"getMembers": `SELECT user_id, username FROM group_members
				INNER JOIN user ON user_id=id
				WHERE group_id=?`,
	"getGroupCreator": "SELECT creator FROM groups WHERE id=?",
	"addToGroup":      "INSERT INTO group_members (group_id, user_id) VALUES ($1, $2)",
	"groupInvitables": `SELECT id, username FROM user
  						 WHERE id NOT IN (SELECT user_id from group_members WHERE group_id = $1)
   						AND id NOT IN (SELECT sender FROM notifications WHERE group_id=$1)
   						AND id NOT IN (SELECT receiver FROM notifications WHERE group_id=$1)`,

	// NOTIFICATIONS
	"groupNotification": "INSERT INTO notifications (sender, receiver, type, group_id) VALUES ($1,$2,$3,$4)",
	"getNotifications": `SELECT notif_id,sender, receiver, type, event_id, notifications.group_id, seen, user.username, g.title, e.title FROM notifications 
						 INNER JOIN (SELECT id, username FROM user) as user ON user.id=sender 
						 LEFT JOIN groups g on g.id=notifications.group_id
						 LEFT JOIN events e on e.id=event_id
						 WHERE receiver=$1`,
	"notificationsSeen": "UPDATE notifications SET seen=1 WHERE receiver=?",
	"deleteNotification": `DELETE FROM notifications WHERE sender=$1 
						   AND receiver =$2 AND type=$3 AND event_id=$4 AND group_id=$5`,
	"deleteEventNotification": `DELETE FROM notifications WHERE
		   						receiver=$1 AND type="event" AND event_id=$2 AND group_id=$3`,
	"getUnseen":                 "SELECT 1 FROM notifications WHERE receiver=? AND seen=0",
	"followRequestNotification": `INSERT INTO notifications (sender, receiver, type) VALUES (?, ?, "follow")`,
	"groupPending":              `SELECT sender FROM notifications WHERE (receiver=$1 OR sender=$1) AND (type="invite" OR type="request") AND group_id=$2`,
	"followPending":             `SELECT sender FROM notifications WHERE sender=$1 AND type="follow" AND receiver=$2`,

	// FOLLOWING
	"isFollower":          `SELECT follower FROM followers WHERE follower = $1 AND followee = $2`,
	"isFollowee":          `SELECT followee FROM followers WHERE followee = $1 AND follower = $2`,
	"getFollowers":        `SELECT follower, username FROM followers INNER JOIN user ON user.id = follower WHERE followee = ?`,
	"getFollowees":        `SELECT followee, username FROM followers INNER JOIN user ON user.id = followee WHERE follower = ?`,
	"removeFollowRequest": `DELETE FROM notifications WHERE sender = ? AND receiver = ? AND type = "follow"`,
	"getFollowRequests":   `SELECT sender, username FROM notifications INNER JOIN user ON id = sender WHERE receiver = ? AND type = "follow"`,
	"addFollower":         "INSERT INTO followers (follower, followee) VALUES ($1,$2)",
	"unfollow":            "DELETE FROM followers WHERE follower=$1 AND followee=$2",

	// CHAT
	"getPrivateChats": `
					SELECT u.contact, u.username, p.seen FROM
					((SELECT follower as contact FROM followers WHERE followee=$1
					UNION
					SELECT followee AS contact FROM followers WHERE follower=$1)
					INNER JOIN user ON contact=id) AS u 
					LEFT JOIN (SELECT sender, seen FROM private_chat_status WHERE receiver=$1) AS p ON u.contact=p.sender`,

	"getGroupChats": ` SELECT group_id, title, seen FROM  
   						(SELECT group_id FROM group_members WHERE user_id=$1)
   					INNER JOIN groups ON group_id=id
   					LEFT JOIN (SELECT sender, seen FROM group_chat_status WHERE receiver=$1) ON group_id=sender`,
	"getAllUserMessages": `SELECT p.id, user_from_id, user_to_id, time, message, receiver.username, sender.username FROM 
	   					((SELECT private_message.id, user_from_id, user_to_id, time, message FROM private_message
	  					 WHERE (user_from_id=$1 OR user_to_id=$1) AND private_message.id > $2) AS p
	   					INNER JOIN user AS receiver ON p.user_to_id=receiver.id
	   					INNER JOIN user AS sender ON p.user_from_id=sender.id) `,
	"getPrivateChatMessages": `SELECT user_from_id, time, message, id
		   					FROM private_message 
		  					 WHERE (user_from_id=$1 AND user_to_id=$2) OR (user_from_id=$2 AND user_to_id=$1)
		  					 ORDER BY time DESC
		   					LIMIT $3, $4`,
	"getGroupChatMessages": `SELECT user_from_id, time, message, id
		 					FROM group_message 
							 WHERE group_to_id = $1
		 						ORDER BY time DESC
		 					LIMIT $2, $3`,
	"addPrivateChatMessage": `INSERT INTO private_message (user_from_id, user_to_id, time, message) VALUES (?, ?, ?, ?)`,
	"addGroupChatMessage":   `INSERT INTO group_message (user_from_id, group_to_id, time, message) VALUES (?, ?, ?, ?)`,
	"addChatStatus":         `INSERT INTO private_chat_status (receiver, sender, seen) VALUES ($1, $2, 1)`,
	"updateChatStatus":      `UPDATE private_chat_status SET seen=$1 WHERE (sender=$2 AND receiver=$3)`,
	"addGroupChatStatus":    `INSERT INTO group_chat_status (sender, receiver, seen) VALUES ($1, $2, 1)`,
	"updateGroupChatStatus": `UPDATE group_chat_status SET seen=$1 WHERE (sender=$2 AND receiver=$3)`,

	//EVENTS
	"getEvents": `SELECT id, title, description, creator, date, group_id, created_at, status
				  FROM (SELECT * FROM events WHERE group_id=$1)
				  LEFT JOIN (SELECT event_id, status FROM event_status WHERE user_id=$2)
				  ON id=event_id`,
	"getActiveEventId": `SELECT id FROM events WHERE group_id=$1 AND date > $2`,
	"createEvent":      "INSERT INTO events (title, description, creator, date, group_id, created_at) VALUES ($1, $2, $3, $4, $5, $6)",
	"statusChangeAllowed": `SELECT id FROM events e
							INNER JOIN group_members gm ON e.group_id = gm.group_id
							WHERE  e.group_id=$1 AND e.id=$2 AND gm.user_id=$3`,
	"changeEventStatus": `INSERT INTO event_status (event_id, user_id, status) VALUES($1, $2, $3)
					      ON CONFLICT DO UPDATE SET status=$3`,
	"getEventList": `SELECT user_id, user.username, status FROM event_status 
					INNER JOIN user ON user_id=user.id
					WHERE event_id=?`,
	"eventNotification": `INSERT INTO notifications (sender, receiver, type, event_id, group_id) VALUES ($1, $2, $3,$4, $5)`,
}
