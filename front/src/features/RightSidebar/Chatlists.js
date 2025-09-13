import { useEffect } from "react"
import { useNavigate } from "react-router-dom"
import { chatSeen } from "../Chat/services"
import { chatStore } from "../Chat/store"
import Badge from "react-bootstrap/Badge"
import ListGroup from "react-bootstrap/ListGroup"
export const ChatLists = () => {
  const navigate = useNavigate()
  const privateChat = chatStore(state => state.private)
  const groupChat = chatStore(state => state.group)
  const makeSeen = chatStore(state => state.makeSeen)
  const makeGroupSeen = chatStore(state => state.makeGroupSeen)

  const seen = "d-flex justify-content-between align-items-start"
  const unseen = "d-flex justify-content-between align-items-start"

  useEffect(() => {
    chatStore.getState().fetchChats()
  }, [privateChat, groupChat])

  return (
    <div style={{ minHeight: "90vh" }}>
      <ListGroup as="ol">
        <ListGroup.Item variant="dark" className="">
          Private chat
        </ListGroup.Item>
        {privateChat.map(chat => (
          <ListGroup.Item
            action
            variant="light"
            as="li"
            key={chat.id}
            style={{ cursor: "pointer" }}
            className={chat.seen ? seen : unseen}
            onClick={() => {
              if (!chat.seen) {
                makeSeen(chat)
                chatSeen({ sender: chat.id, type: "private" })
              }
              navigate("/chat/" + chat.id)
            }}
          >
            <div className="ms-2 me-auto">{chat.name}</div>
            {() => {
              if (!chat.seen) {
                return <Badge bg="secondary">New</Badge>
              }

              return null
            }}
          </ListGroup.Item>
        ))}
      </ListGroup>
      <ListGroup as="ol">
        <ListGroup.Item variant="dark" className="mt-2">
          Group chat
        </ListGroup.Item>
        {groupChat.map(chat => (
          <ListGroup.Item
            action
            variant="light"
            as="li"
            key={chat.id.toString() + "group"}
            style={{ cursor: "pointer" }}
            className="d-flex justify-content-between align-items-start"
            onClick={() => {
              if (!chat.seen) {
                makeGroupSeen(chat)
                chatSeen({ sender: chat.id, type: "group" })
              }
              navigate("/chat/group" + chat.id)
            }}
          >
            <div className="ms-2 me-auto">{chat.name}</div>
            {() => {
              if (!chat.seen) {
                return <Badge bg="secondary">New</Badge>
              }

              return null
            }}
          </ListGroup.Item>
        ))}
      </ListGroup>
    </div>
  )
}
