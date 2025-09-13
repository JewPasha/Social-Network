import React, { useEffect, useState } from "react"
import { ListGroup } from "react-bootstrap"
import { useParams } from "react-router-dom"
import { EventModal } from "./EventModal"
import { eventStore } from "./store"
import { AtendStatus } from "./types"

export const EventsView = () => {
  const [modalShow, setModalShow] = React.useState(false)

  const groupEvents = eventStore(state => state.groupEvents)
  const { id } = useParams()

  const [modalEvent, setModalEvent] = useState({
    id: 0,
    title: "",
    description: "",
    creator: 0,
    date: "",
    group: 0,
    createdAt: "",
    status: AtendStatus.unknown
  })

  const modalOpen = f => {
    setModalShow(true)
    setModalEvent({
      id: f.id,
      title: f.title,
      description: f.description,
      creator: f.creator,
      date: f.date,
      group: f.group,
      createdAt: f.createdAt,
      status: f.status
    })
  }
  const modalClose = () => {
    setModalShow(false)
    eventStore.getState().getEvents()
  }

  const userSatus = f => {
    switch (f.status) {
      case 1:
        return "Going"
      case 0:
        return "Not Going"
      default:
        return "New Event"
    }
  }

  useEffect(() => {
    eventStore.getState().getEvents()
  }, [id])

  return (
    <div>
      <ListGroup defaultActiveKey="#link1">
        {groupEvents ? (
          groupEvents.map(f => (
            <ListGroup.Item
              key={f.id}
              action
              variant="light"
              onClick={() => modalOpen(f)}
            >
              Title: {f.title} Date:{" "}
              {new Date(Date.parse(f.date)).toLocaleDateString("en-GB")} Status:{" "}
              {userSatus(f)}
            </ListGroup.Item>
          ))
        ) : (
          <ListGroup.Item>No events jet!</ListGroup.Item>
        )}
      </ListGroup>
      <EventModal
        show={modalShow}
        onHide={() => modalClose()}
        stuff={modalEvent}
      />
    </div>
  )
}
