import { useEffect, useState } from "react"
import { userStore } from "../User/uStore"
import { MessageContainer } from "./MessageContainer"
import { getChatMessages, sendChatMessage } from "./services"
import { chatStore } from "./store"
import InputEmoji from "react-input-emoji"
export const ChatContainer = props => {
  const currentUserId = userStore(state => state.userId)
  const [messageToSend, setMessageToSend] = useState("")
  const [loading, setLoading] = useState(false)
  const [oldMessagesLoaded, setOldMessagesLoaded] = useState(false)
  const resetChat = chatStore(state => state.resetActiveChat)
  const [chatId, setChatId] = useState(props.id + props.type)

  useEffect(() => {
    setChatId(props.id + props.type)
    resetChat()
    setOldMessagesLoaded(false)
  }, [props])
  useEffect(() => {
    chatStore.getState().changeActiveChat({
      type: props.type,
      seen: true,
      name: "",
      id: props.id,
      online: ""
    })
    return () => {
      setMessageToSend("")
      chatStore.setState({ activeChat: null })
    }
  }, [chatId])
  const loadMoreMessages = id => {
    setLoading(true)
    getChatMessages({
      start: chatStore.getState().activeChatOffset,
      limit: 10,
      type: props.type,
      id: id
    }).then(res => {
      if (res.length === 0) {
        setOldMessagesLoaded(true)
      } else {
        chatStore.getState().incrementOffset(res.length)
        chatStore.getState().prependToActiveChat(res.reverse())
      }
      setLoading(false)
    })
  }
  const send = () => {
    if (messageToSend.length > 0) {
      sendChatMessage({
        type: props.type,
        id: props.id,
        message: messageToSend
      })
      chatStore.getState().appendToActiveChat([
        {
          message: messageToSend,
          sender: "me",
          time: new Date(Date.now()).toString(),
          senderId: currentUserId,
          id: Number(new Date().getTime().toString())
        }
      ])
      chatStore.getState().incrementOffset(1)
      setMessageToSend("")
    }
  }
  const styles = {
    container: {
      height: 450
    }
  }
  return (
    <section className="mt-2">
      <div className="container overflow-auto  " style={styles.container}>
        <div className="row d-flex justify-content-center">
          <div className="card" id="chat2">
            <div className="h-full overflow-auto bg-quint rounded-t-lg">
              <MessageContainer
                currentUserId={currentUserId}
                type={props.type}
                scrollToTopCallback={() =>
                  !oldMessagesLoaded && !loading
                    ? loadMoreMessages(props.id)
                    : () => {}
                }
              />
            </div>

            <div className=" text-muted d-flex justify-content-start align-items-center p-3 position-sticky fixed-bottom">
              <InputEmoji
                borderRadius="0"
                value={messageToSend}
                maxLength={200}
                onChange={setMessageToSend}
                placeholder="Type a message"
                onKeyDown={e => {
                  if (e.key === "Enter" && !e.shiftKey) {
                    e.preventDefault()
                    send()
                  }
                }}
              />
              <button
                className="btn btn-warning"
                type="button"
                id="button-addon2"
                onClick={send}
              >
                Send
              </button>
            </div>
          </div>
        </div>
      </div>
    </section>
  )
}
