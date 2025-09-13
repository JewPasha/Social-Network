import { useEffect, useState } from "react"
import { useParams } from "react-router-dom"
import { GenericButton } from "../../components/GenericButton"
import { userStore } from "../User/uStore"
import { GroupPosts } from "./groupPosts"
import { InviteToGroup } from "./InviteToGroup"
import { getGroupInfo, getGroupPending, sendGroupRequest } from "./servise"
import Tab from "react-bootstrap/Tab"
import Tabs from "react-bootstrap/Tabs"
import { CreateEvent } from "../GroupEvents/CreateEvent"
import { EventsView } from "../GroupEvents/Events"
import { eventStore } from "../GroupEvents/store"

export const GroupInfo = () => {
  const { id } = useParams()
  const [info, setInfo] = useState({
    id: 0,
    title: "",
    description: "",
    imagePath: "",
    creator: 0,
    member: false
  })
  const [pendingRequest, setPendingRequest] = useState()
  const userId = userStore.getState().userId
  eventStore.setState(state => ({ groupId: Number(id) }))

  const loadProfile = async () => {
    const pinfo = await getGroupInfo(Number(id))
    setInfo(pinfo)
  }

  useEffect(() => {
    loadProfile()
  }, [id])

  useEffect(() => {
    getGroupPending({ groupID: Number(id) })
      .then(response => {
        setPendingRequest(response)
      })
      .then(() => {})
  }, [id])

  useEffect(() => {
    getGroupPending({ groupID: Number(id) })
      .then(response => {
        setPendingRequest(response)
      })
      .then(() => {})
  }, [])

  return (
    <div>
      <div className="card mt-2 mb-3">
        <div className="row g-0">
          <div className="col-md-4">
            <img
              src={"/images/" + info.imagePath}
              style={{ maxHeight: "150px" }}
              className="img-fluid rounded-start"
              alt="No image"
              onError={e => {
                e.currentTarget.src = "/logo192.png"
              }}
            />
          </div>
          <div className="col-md-8">
            <div className="card-body">
              <h1 className="card-title">{info.title}</h1>
              <div>
                <p>
                  <span style={{ fontSize: "22px" }}>Description:</span> <br />{" "}
                  {info.description}
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div className="m-1">
        {info.member ? (
          <div>
            <Tabs
              defaultActiveKey="Events"
              id="fill-tab-example"
              className="mb-3 text-success"
              fill
            >
              <Tab eventKey="InviteToGroup" title="Invite to group">
                <InviteToGroup groupId={info.id} />
              </Tab>
              <Tab eventKey="GroupPosts" title="Group Posts">
                <GroupPosts />
              </Tab>
              <Tab eventKey="Events" title="Events">
                <EventsView />
              </Tab>
              <Tab eventKey="Create Event" title="Create Event">
                <CreateEvent groupId={info.id} />
              </Tab>
            </Tabs>
          </div>
        ) : pendingRequest != undefined ? (
          pendingRequest.sender == userId ? (
            <div>Request pending...</div>
          ) : pendingRequest.sender == 0 ? (
            <GenericButton
              action={() => {
                setPendingRequest({ sender: userId })
                sendGroupRequest({ groupID: Number(id) })
              }}
              name={"join group"}
              style={"ok"}
            />
          ) : (
            <div>Check your notifications. You are invited to the group!</div>
          )
        ) : (
          "Server error"
        )}
      </div>
    </div>
  )
}
