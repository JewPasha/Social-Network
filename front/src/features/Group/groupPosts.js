import { useEffect, useState } from "react"
import { useParams } from "react-router-dom"
import { PostContainer } from "../Posts/PostContainer"
import { getGroupInfo } from "./servise"

export const GroupPosts = () => {
  const { id } = useParams()
  const [member, setMembership] = useState(true)
  const [group, setGroup] = useState()

  useEffect(() => {
    getGroupInfo(Number(id)).then(response => {
      if (response?.member === false) {
        setMembership(false)
      }
      setGroup(response)
    })
  }, [])

  return (
    <PostContainer
      key={id}
      parent={0}
      editor={group?.member}
      userId={0}
      group={Number(id)}
    />
  )
}
