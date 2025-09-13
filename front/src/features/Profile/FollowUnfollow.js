import { useEffect, useState } from "react"
import {
  getFollowerStatus,
  setProfileStatus,
  sendFollowRequest,
  sendUnfollowRequest
} from "./service"

export const FollowUnfollow = props => {
  const [isFollower, setFollowerStatus] = useState(false)
  const [followStatus, setFollowStatus] = useState(false)

  useEffect(() => {
    getFollowerStatus({ user_id: props.profile.id }).then(response => {
      response.status === 1 ? setFollowerStatus(true) : setFollowerStatus(false)
    })
  }, [props.profile])

  const newProfileStatus = () => {
    if (props.profile.public === 1) {
      setProfileStatus(0)
    } else {
      setProfileStatus(1)
    }
  }

  const follow = () => {
    sendFollowRequest({ userID: props.profile.id }).then(res => {
      if (res === "following") {
        setFollowerStatus(true)
        //chatStore.getState().fetchChats();
      } else if (res === "pending") {
        setFollowStatus(true)
      } else {
        alert("something went wrong")
      }
    })
  }
  const unFollow = () => {
    sendUnfollowRequest({ userID: props.profile.id }).then(res => {
      console.log(res)
      if (res == "success") {
        setFollowStatus(false)
        location.reload()
      } else {
        alert("something went wrong")
      }
    })
  }

  return (
    <div>
      <div id="follow-settings">
        {props.profile ? (
          isFollower ? (
            <div className="flex justify-between w-20">
              <button
                onClick={() => {
                  unFollow()
                }}
              >
                Unfollow
              </button>
            </div>
          ) : props.userId == props.profile.id ? (
            <div className="form-check form-switch">
              <input
                className="form-check-input"
                type="checkbox"
                id="flexSwitchCheckDefault"
                checked={props.profile.public === 0}
                onChange={() => {
                  newProfileStatus()
                  location.reload()
                }}
              />
              <label
                className="form-check-label"
                htmlFor="flexSwitchCheckDefault"
              >
                Profile is{" "}
                <b>{props.profile.public != 0 ? "public" : "private"}</b>
              </label>
            </div>
          ) : !followStatus ? (
            <button
              onClick={() => {
                follow()
              }}
            >
              Follow
            </button>
          ) : (
            <div>Follow request sent</div>
          )
        ) : (
          "loading"
        )}
      </div>
    </div>
  )
}
