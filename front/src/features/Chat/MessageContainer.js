import { Observer } from "../../components/Observer"
import { Message } from "./Message"
import { chatStore } from "./store"
export const MessageContainer = props => {
  const activeChatMessages = chatStore(state => state.activeChatMessages)

  return (
    <div className="flex flex-col m-2">
      <Observer
        visibilityChangeCallback={isVisible => {
          if (isVisible) {
            props.scrollToTopCallback()
          }
        }}
      />

      {activeChatMessages.length < 1 ? (
        <div>No messages here</div>
      ) : (
        activeChatMessages.map((m, i) => (
          <Message
            key={m.id}
            message={m}
            scrollIntoView={true}
            currentUser={m.senderId == props.currentUserId}
            index={m.id}
          />
        ))
      )}
    </div>
  )
}
