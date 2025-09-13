import { userStore } from "./uStore"
import { useEffect, useRef, useState } from "react"

const Login = () => {
  const loginError = userStore(state => state.errorMessage)
  const [loginFormState, setLoginFormState] = useState({
    credentials: "",
    password: ""
  })
  const handleChange = event => {
    setLoginFormState({
      ...loginFormState,
      [event.target.name]: event.target.value
    })
  }
  useEffect(() => {
    userStore.setState({ errorMessage: "" })
  }, [])

  const passwordRef = useRef(null)

  return (
    <div className="row g-3">
      <b className="text-center pt-3">{loginError}</b>

      <div className="col-md-6">
        <input
          className="form-control"
          autoFocus
          type="text"
          placeholder="Username / e-mail"
          name="credentials"
          value={loginFormState.credentials}
          onChange={handleChange}
        ></input>
      </div>
      <div className="col-md-6">
        <input
          className="form-control"
          ref={passwordRef}
          type="password"
          placeholder="Password"
          name="password"
          value={loginFormState.password}
          onKeyDown={e => {
            if (e.key === "Enter") {
              userStore.getState().login(loginFormState)
            }
          }}
          onChange={handleChange}
        ></input>
      </div>

      <div className="text-center">
        <button
          className="btn btn-outline-secondary"
          name="Login"
          onClick={() => userStore.getState().login(loginFormState)}
        >
          Login
        </button>
      </div>
    </div>
  )
}

export default Login
