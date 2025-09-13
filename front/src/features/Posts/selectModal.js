import React, { useState } from "react"
import { listStore } from "../LeftSidebar/store"
import { Modal, Button } from "react-bootstrap"

export const SelectModal = props => {
  const users = listStore(state => state.Ulist)
  const [selected, setSelected] = useState([])

  const [show, setShow] = useState(props.show)
  const handleClose = () => setShow(false)

  const handleSelect = e => {
    if (e.target.checked) {
      setSelected([...selected, e.target.name])
    } else {
      setSelected(selected.filter(user => user !== e.target.name))
    }
  }

  return (
    <>
      <Modal show={show} onHide={handleClose}>
        <Modal.Header closeButton>
          <Modal.Title>Select users</Modal.Title>
        </Modal.Header>
        <Modal.Body>
          {users ? (
            users.map(user => {
              return (
                <div className=" " key={user.id}>
                  <label htmlFor={user.username}>{user.username}</label>
                  <input
                    type="checkbox"
                    id={String(user.id)}
                    name={user.username}
                    className=""
                    onChange={handleSelect}
                  />
                </div>
              )
            })
          ) : (
            <p className="ml-4 mt-2">No users</p>
          )}
        </Modal.Body>
        <Modal.Footer>
          <Button variant="secondary" onClick={props.close}>
            Cancel
          </Button>
          <Button
            variant="primary"
            onClick={() => props.applyChanges(selected.join(","))}
          >
            Save Changes
          </Button>
        </Modal.Footer>
      </Modal>
    </>
  )
}
