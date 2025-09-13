import { useState } from "react"
import Login from "../features/User/Login"
import Registration from "../features/User/Register"

export default function LoginRegisterPage() {
  const [loginRegisterState, setLoginRegisterState] = useState(false)

  const styles = {
    container: {
      width: 700
    }
  }
  return (
    <div
      className="container p-5 mt-3 border border-dark bg-light"
      style={styles.container}
    >
      <div className="row">
        <button
          className="col-md-6 border rounded-start p-2 "
          onClick={() => setLoginRegisterState(false)}
        >
          Login
        </button>

        <button
          className=" col-md-6 border rounded-end p-2 "
          onClick={() => setLoginRegisterState(true)}
        >
          Create an Account
        </button>
      </div>
      {loginRegisterState ? <Registration /> : <Login />}
    </div>
  )
}
