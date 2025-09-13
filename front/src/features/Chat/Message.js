import { useEffect, useRef } from "react"
import { userStore } from "../User/uStore"
export const Message = props => {
  const userName = userStore(state => state.onLineUser)
  const messagesEndRef = useRef(null)
  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView()
  }
  useEffect(() => {
    scrollToBottom()
  }, [props.message])
  return (
    <div>
      {props.currentUser ? (
        <div>
          <div className="card m-1 ">
            <div className="card-body">
              <div className="row border-bottom">
                <h6 className="col card-subtitle mb-2">{userName} </h6>
                <h6 className="col card-subtitle mb-2 text-muted text-end">
                  {new Date(Date.parse(props.message.time)).toLocaleDateString(
                    "en-GB"
                  )}{" "}
                  {new Date(Date.parse(props.message.time)).toLocaleTimeString(
                    "en-GB"
                  )}
                </h6>
              </div>
              <p>{props.message.message}</p>
            </div>
          </div>
        </div>
      ) : (
        <div>
          <div className="card m-1" style={{ backgroundColor: "#f0f2f0" }}>
            <div className="card-body">
              <div className="row border-bottom">
                <h6 className="col card-subtitle mb-2">
                  {props.message.sender}{" "}
                </h6>
                <h6 className="col card-subtitle mb-2 text-muted text-end">
                  {new Date(Date.parse(props.message.time)).toLocaleDateString(
                    "en-GB"
                  )}{" "}
                  {new Date(Date.parse(props.message.time)).toLocaleTimeString(
                    "en-GB"
                  )}
                </h6>
              </div>
              <p>{props.message.message}</p>
            </div>
          </div>
        </div>
      )}
      <div ref={messagesEndRef} />
    </div>
  )
}
