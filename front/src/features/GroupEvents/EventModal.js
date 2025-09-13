import Modal from "react-bootstrap/Modal"
import Card from "react-bootstrap/Card"
import { eventStore } from "./store"
import { notificationsStore } from "../Notifications/store"
import { eventStatuChange } from "./service"
import { GoingSate } from "../Group/types"

export const EventModal = props => {
  const attendHandler = status => () => {
    eventStatuChange({
      eventId: props.stuff.id,
      groupId: props.stuff.group,
      status: status
    }).then(response => {
      eventStore
        .getState()
        .updateEvent({ ...props.stuff, status: !props.stuff.status })
      notificationsStore
        .getState()
        .removeEventNotificationByEventID(props.stuff.id)
      notificationsStore.getState().loadUnseenNotificationCountFromServer()
    })
  }

  return (
    <Modal
      {...props}
      size="lg"
      aria-labelledby="contained-modal-title-vcenter"
      centered
    >
      <Modal.Header closeButton>
        <Modal.Title id="contained-modal-title-vcenter">
          {props.stuff.title}
        </Modal.Title>
      </Modal.Header>
      <Card>
        <Card.Body>
          <Card.Subtitle className="mb-2 text-muted">
            Date:{" "}
            {new Date(Date.parse(props.stuff.date)).toLocaleDateString("en-GB")}
          </Card.Subtitle>
          <Card.Text>Description: {props.stuff.description}</Card.Text>
          <div>
            <input
              type="radio"
              id={props.stuff.id + "-can"}
              onChange={attendHandler(true)}
              defaultChecked={props.stuff.status == GoingSate.yes}
              name={props.stuff.id.toString() + "event"}
            />
            <label className="mx-1 border-r-2 p-1" htmlFor="going">
              Going
            </label>
            <input
              type="radio"
              id={props.stuff.id + "-cannot"}
              onChange={attendHandler(false)}
              defaultChecked={props.stuff.status == GoingSate.no}
              name={props.stuff.id.toString() + "event"}
            />
            <label className="mx-1" htmlFor="not going">
              Can't go
            </label>
          </div>
        </Card.Body>
      </Card>
    </Modal>
  )
}
