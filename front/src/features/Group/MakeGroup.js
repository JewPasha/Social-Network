import { useState } from "react"
import { useNavigate } from "react-router-dom"
import { GenericButton } from "../../components/GenericButton"
import { userStore } from "../User/uStore"
import { createGroup } from "./servise"

export const MakeNewGroup = () => {
  let userId = userStore.getState().userId
  const navigate = useNavigate()
  const [NewGroupState, setNewGroupState] = useState({
    title: "",
    description: "",
    image: "",
    creator: userId
  })
  const handleChange = event => {
    setNewGroupState({
      ...NewGroupState,
      [event.target.name]: event.target.value
    })
  }
  const handleFileChange = event => {
    setNewGroupState({
      ...NewGroupState,
      [event.target.name]: event.target.files[0]
    })
  }

  return (
    <div className="card m-3">
      <div className="card-header">Make a new group</div>
      <div className="card-body">
        <div className="col-md-12 ">
          <label className="form-label">Title</label>
          <input
            className="form-control"
            type="text"
            placeholder="Title"
            name="title"
            value={NewGroupState.title}
            onChange={handleChange}
          />
        </div>
        <div className="col-md-12">
          <label className="form-label">Group description</label>
          <input
            className="form-control"
            type="text"
            placeholder="Group description"
            name="description"
            value={NewGroupState.description}
            onChange={handleChange}
          />
        </div>
        <div className="col-md-12">
          <label
            htmlFor="profilepic"
            className="p-1  cursor-pointer text-sm hover:font-semibold"
          >
            Add group picture
          </label>
          <input
            name="image"
            className="form-control"
            type="file"
            id="grouppic"
            onChange={handleFileChange}
          />
        </div>
        <div className="mt-3">
          <GenericButton
            name="Create Group"
            style="neutral"
            action={() => {
              if (formIsValid(NewGroupState)) {
                createGroup(NewGroupState).then(() => {})
                navigate("/")
                window.location.reload()
              }
            }}
          />
        </div>
      </div>
    </div>
  )
}

const formIsValid = form => {
  if (form.title.length < 1) {
    alert("Title cannot be empty")
    return false
  }
  if (form.description.length < 1) {
    alert("Description cannot be empty")
    return false
  }
  return true
}
