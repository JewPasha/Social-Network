import { useEffect, useState } from "react"
import { GenericButton } from "../../components/GenericButton"
import { createEvent } from "./service"

export const CreateEvent = props => {
  const [eventForm, setEventForm] = useState({
    group: 0,
    title: "",
    description: "",
    date: ""
  })

  const handleChange = evt => {
    setEventForm({
      ...eventForm,
      [evt.target.name]: evt.target.value
    })
  }

  useEffect(() => {
    setEventForm({
      title: "",
      description: "",
      date: "",
      group: props.groupId
    })
  }, [props.groupId])

  const handleSubmit = () => {
    if (formIsValid(eventForm)) {
      createEvent(eventForm).then(success => {
        success ? window.location.reload() : alert("Something went wrong")
      })
    }
  }

  return (
    <div className="card">
      <div className="card-body">
        <div className="col-md-12">
          <label className="form-label">title</label>
          <input
            className="form-control"
            type="text"
            placeholder="title"
            name="title"
            value={eventForm.title}
            onChange={handleChange}
          />
        </div>

        <div className="col-md-12">
          <label className="form-label">description</label>
          <input
            className="form-control"
            type="description"
            placeholder="description"
            name="description"
            value={eventForm.description}
            onChange={handleChange}
          />
        </div>
        <div className="col-md-12">
          <label className="form-label">date</label>
          <input
            className="form-control"
            type="date"
            placeholder="date"
            name="date"
            value={eventForm.date}
            onChange={handleChange}
          />
        </div>
        <div className="mt-3">
          <GenericButton name={"Create"} style="ok" action={handleSubmit} />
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
  if (new Date(form.date) < new Date()) {
    alert("Date has to be in the future")
    return false
  }

  if (form.date.length === 0) {
    alert("Date cannot be empty")
    return false
  }
  return true
}
