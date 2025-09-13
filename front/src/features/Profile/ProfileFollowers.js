import { useEffect, useState } from "react"
import { getAllFollowers } from "./service"
import ListGroup from "react-bootstrap/ListGroup"
import { useNavigate } from "react-router-dom"

export const ProfileFollowers = props => {
  const [followers, setfollowers] = useState()
  const navigate = useNavigate()

  useEffect(() => {
    getAllFollowers(props).then(response => {
      console.log(response)
      setfollowers(response.followers)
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
