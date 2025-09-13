import { useEffect } from "react"
import { GenericButton } from "../../components/GenericButton"
import { sendFollowerResponse, sendNotificationResponse } from "./services"
import { notificationsStore } from "./store"
import ListGroup from "react-bootstrap/ListGroup"
import { useNavigate } from "react-router-dom"

export const Notifications = () => {
  const navigate = useNavigate()
  const notifsGroup = notificationsStore(state => state.group)
  const notifsFollow = notificationsStore(state => state.follow)
  const notifsEvent = notificationsStore(state => state.event)

  const acceptFollower = (notifId, senderId) => {
    notificationsStore.getState().removeFollowRequestNotificationByID(notifId)
    sendFollowerResponse({ userID: senderId, accept: 1 }).then(() => {})
  }

  const declineFollower = (notifId, senderId) => {
    notificationsStore.getState().removeFollowRequestNotificationByID(notifId)
    sendFollowerResponse({ userID: senderId, accept: 0 })
  }

  const acceptGroupInvite = (notifId, senderId, groupId, type) => {
    notificationsStore.getState().removeGroupNotificationByID(notifId)
    sendNotificationResponse({
      sender: senderId,
      type: type,
      groupId: groupId,
      response: true
    })
  }

  const declineGroupInvite = (notifId, senderId, groupId, type) => {
    notificationsStore.getState().removeGroupNotificationByID(notifId)
    sendNotificationResponse({
      sender: senderId,
      type: type,
      groupId: groupId,
      response: false
    })
  }

  const goToEvents = notif => {
    sendNotificationResponse({
      sender: notif.from,
      type: "event",
      eventId: notif.eventId,
      groupId: notif.groupId,
      response: false
    })

    notificationsStore.getState().removeEventNotificationByID(notif.id)
    notificationsStore.getState().loadUnseenNotificationCountFromServer()
    navigate("group/" + notif.groupId)
  }

  useEffect(() => {
    notificationsStore.getState().markNotificationsSeen()
  }, [])

  return (
    <div className="flex flex-col m-2">
      <ListGroup as="ol">
        <ListGroup.Item variant="dark" className="">
          Follow Requests
        </ListGroup.Item>
        {notifsFollow.length == 0 ? (
          <ListGroup.Item>You don't have follow request(s).</ListGroup.Item>
        ) : (
          notifsFollow.map(notif => (
            <ListGroup.Item
              as="li"
              key={notif.id}
              className="d-flex justify-content-between align-items-start"
            >
              <div className="ms-2 me-auto">{notif.username}</div>
              <GenericButton
                name="Accept"
                style="ok"
                action={() => acceptFollower(notif.id, notif.from)}
              />
              <GenericButton
                name="Decline"
                style="cancel"
                action={() => declineFollower(notif.id, notif.from)}
              />
            </ListGroup.Item>
          ))
        )}
      </ListGroup>
      <ListGroup as="ol">
        <ListGroup.Item variant="dark" className="">
          Group Requests
        </ListGroup.Item>
        {notifsGroup.length == 0 ? (
          <ListGroup.Item>You don't have group request(s).</ListGroup.Item>
        ) : (
          notifsGroup.map(notif => (
            <ListGroup.Item
              as="li"
              key={notif.id}
              className="d-flex justify-content-between align-items-start"
            >
              <div className="ms-2 me-auto">
                {notif.username}
                {notif.type === "invite"
                  ? " invited you to join group: "
                  : " wants to join group: "}
                {notif.title}
              </div>
              <GenericButton
                name="Accept"
                style="ok"
                action={() =>
                  acceptGroupInvite(
                    notif.id,
                    notif.from,
                    notif.groupId,
                    notif.type
                  )
                }
              />
              <GenericButton
                name="Decline"
                style="cancel"
                action={() =>
                  declineGroupInvite(
                    notif.id,
                    notif.from,
                    notif.groupId,
                    notif.type
                  )
                }
              />
            </ListGroup.Item>
          ))
        )}
      </ListGroup>
      <ListGroup as="ol">
        <ListGroup.Item variant="dark" className="">
          Event Requests
        </ListGroup.Item>
        {notifsEvent.length == 0 ? (
          <ListGroup.Item>You don't have event request(s).</ListGroup.Item>
        ) : (
          notifsEvent.map(notif => (
            <ListGroup.Item
              as="li"
              key={notif.id}
              className="d-flex justify-content-between align-items-start"
            >
              <div className="ms-2 me-auto">
                From user: {notif.username}, event name {notif.title} {notif.id}
              </div>
              <GenericButton
                name="Go to events"
                style="ok"
                action={() => goToEvents(notif)}
              />
            </ListGroup.Item>
          ))
        )}
      </ListGroup>
    </div>
  )
}
