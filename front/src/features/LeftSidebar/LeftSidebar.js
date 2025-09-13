import { useEffect } from "react"
import { useNavigate } from "react-router-dom"
import { listStore } from "./store"
import ListGroup from "react-bootstrap/ListGroup"

export const ListUsersAndGroups = () => {
  const navigate = useNavigate()
  const userList = listStore(state => state.Ulist)
  const groupList = listStore(state => state.Glist)

  useEffect(() => {
    listStore.getState().fetchUserList()
    listStore.getState().fetchGroupList()
  }, [])

  return (
    <div style={{ minHeight: "90vh" }}>
      <ListGroup as="ol">
        <ListGroup.Item variant="dark" className="">
          All Users
        </ListGroup.Item>
        {userList.map(user => (
          <ListGroup.Item
            action
            variant="light"
            as="li"
            key={user.id}
            style={{ cursor: "pointer" }}
            className="d-flex justify-content-between align-items-start"
            onClick={() => {
              navigate("/profile/" + user.id)
            }}
          >
            <div className="ms-2 me-auto">{user.username}</div>
          </ListGroup.Item>
        ))}
      </ListGroup>

      <ListGroup as="ol">
        <ListGroup.Item variant="dark" className="mt-2">
          All Groups
        </ListGroup.Item>
        {groupList.map(group => (
          <ListGroup.Item
            action
            variant="light"
            as="li"
            key={group.id}
            style={{ cursor: "pointer" }}
            className="d-flex justify-content-between align-items-start"
            onClick={() => {
              navigate("/group/" + group.id)
            }}
          >
            <div className="ms-2 me-auto">{group.title}</div>
          </ListGroup.Item>
        ))}
      </ListGroup>
    </div>
  )
}
