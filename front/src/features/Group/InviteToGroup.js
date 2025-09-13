import { useEffect, useState } from "react"
import { getGroupInvitables, sendInvite } from "./servise"
import ListGroup from "react-bootstrap/ListGroup"
import { Container, Row, Col } from "react-bootstrap"

export const InviteToGroup = props => {
  let [invitables, setInvitables] = useState([])

  const handleSendInvite = e => {
    const target = e.target
    let userId = parseInt(target.dataset.id)
    sendInvite({ groupID: props.groupId, id: userId })
    target.disabled = true
    target.textContent = "Sent"
  }

  useEffect(() => {
    getGroupInvitables({ groupID: props.groupId }).then(response => {
      setInvitables(response)
    })
  }, [getGroupInvitables])

  return (
    <ListGroup>
      {invitables.length != 0 ? (
        <div>
          {invitables.map(user => (
            <ListGroup.Item key={user.id}>
              <Container>
                <Row>
                  <Col xs={10}>{user.username}</Col>
                  <Col>
                    <button
                      data-id={user.id}
                      className=" d-grid col-12"
                      onClick={handleSendInvite}
                    >
                      Send
                    </button>
                  </Col>
                </Row>
              </Container>
            </ListGroup.Item>
          ))}
        </div>
      ) : (
        <ListGroup.Item>Nobody to invite!</ListGroup.Item>
      )}
    </ListGroup>
  )
}
