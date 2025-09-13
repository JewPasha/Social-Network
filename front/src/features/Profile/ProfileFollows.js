import { useEffect, useState } from "react"
import { getAllFollowing } from "./service"
import ListGroup from "react-bootstrap/ListGroup"
import { useNavigate } from "react-router-dom"

export const ProfileFollows = props => {
  const [followers, setfollowers] = useState()
  const navigate = useNavigate()

  useEffect(() => {
    getAllFollowing(props).then(response => {
      setfollowers(response.followees)
    })
  }, [])

  return (
    <ListGroup defaultActiveKey="#link1">
      {followers ? (
        followers.map(f => (
          <ListGroup.Item
            key={f.id}
            action
            variant="light"
            onClick={() => {
              navigate("/profile/" + f.id)
            }}
          >
            {f.username}
          </ListGroup.Item>
        ))
      ) : (
        <div className="flex justify-center mt-10">Not following anyone!</div>
      )}
    </ListGroup>
  )
}
