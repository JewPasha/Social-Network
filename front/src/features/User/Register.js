import { useEffect, useState } from "react"
import { GenericButton } from "../../components/GenericButton"
import { userStore } from "./uStore"

const Registration = () => {
  const registrationError = userStore(state => state.registrationErrorMessage)

  useEffect(() => {
    userStore.setState({ registrationErrorMessage: "" })
  }, [])

  const [registrationState, setRegistrationState] = useState({
    username: "",
    password: "",
    email: "",
    firstName: "",
    lastName: "",
    birthday: "",
    nickname: "",
    aboutMe: "",
    image: ""
  })

  const handleChange = evt => {
    setRegistrationState({
      ...registrationState,
      [evt.target.name]: evt.target.value
    })
  }
  const handleFileChange = event => {
    console.log(event)
    setRegistrationState({
      ...registrationState,
      [event.target.name]: event.target.files[0]
    })
  }

  return (
    <div className="row g-3">
      <b className="text-center pt-3">{registrationError}</b>
      <div className="col-md-6">
        <label className="form-label">Username</label>
        <input
          className="form-control"
          type="text"
          placeholder="Username"
          name="username"
          value={registrationState.username}
          onChange={handleChange}
        />
      </div>
      <div className="col-md-6">
        <label className="form-label">E-mail</label>
        <input
          className="form-control"
          type="text"
          placeholder="E-mail"
          name="email"
          value={registrationState.email}
          onChange={handleChange}
        />
      </div>
      <div className="col-md-6">
        <label className="form-label">First name</label>
        <input
          className="form-control"
          type="text"
          placeholder="First name"
          name="firstName"
          value={registrationState.firstName}
          onChange={handleChange}
        />
      </div>
      <div className="col-md-6">
        <label className="form-label">Last name</label>
        <input
          className="form-control"
          type="text"
          placeholder="Last name"
          name="lastName"
          value={registrationState.lastName}
          onChange={handleChange}
        />
      </div>

      <div className="col-md-6">
        <label className="form-label">Password</label>
        <input
          className="form-control"
          type="password"
          placeholder="Password"
          name="password"
          value={registrationState.password}
          onChange={handleChange}
        />
      </div>

      <div className="col-md-6">
        <label className="form-label">Date of Birth</label>
        <input
          className="form-control"
          type="date"
          name="birthday"
          onFocus={e => (e.target.type = "date")}
          value={registrationState.birthday}
          onChange={handleChange}
        />
      </div>

      <div className="col-md-6">
        <label
          htmlFor="profilepic"
          className="p-1  cursor-pointer text-sm hover:font-semibold"
        >
          Profile Picture (optional)
        </label>
        <input
          name="image"
          className="form-control"
          type="file"
          id="profilepic"
          onChange={handleFileChange}
        />
      </div>

      <div className="col-md-6">
        <label className="form-label">Nickname (optional)</label>
        <input
          className="form-control"
          type="text"
          placeholder="Nickname"
          name="nickname"
          value={registrationState.nickname}
          onChange={handleChange}
        />
      </div>

      <div className="col-md-12">
        <label className="form-label">About Me (optional)</label>
        <input
          className="form-control"
          type="text"
          placeholder="About Me"
          name="aboutMe"
          value={registrationState.aboutMe}
          onChange={handleChange}
        />
      </div>

      <div className="text-center">
        <GenericButton
          name="Register"
          style="neutral"
          action={() => userStore.getState().register(registrationState)}
        />
        <br />
      </div>
    </div>
  )
}

export default Registration
