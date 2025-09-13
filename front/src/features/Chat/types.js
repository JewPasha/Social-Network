export let IChat

;(function(IChat ) {
  IChat ["id"] = "id"
  IChat ["type"] = "type"
  IChat ["name"] = "name"
  IChat ["seen"] = "seen"
  IChat ["online"] = "online"
})(IChat  || (IChat  = {}))



export let IChatMessage 

;(function(IChatMessage ) {
  IChatMessage ["time"] = "time"
  IChatMessage ["senderId"] = "senderId"
  IChatMessage ["sender"] = "sender"
  IChatMessage ["message"] = "message"
  IChatMessage ["id"] = "id"

})(IChatMessage  || (IChatMessage  = {}))

export let IChatMessageQuery 

;(function(IChatMessageQuery ) {
  IChatMessageQuery ["type"] = "type"
  IChatMessageQuery ["id"] = "id"
  IChatMessageQuery ["start"] = "start"
  IChatMessageQuery ["limit"] = "limit"

})(IChatMessageQuery  || (IChatMessageQuery  = {}))

export let IChatSendMessage

;(function(IChatSendMessage) {
  IChatSendMessage["type"] = "type"
  IChatSendMessage["id"] = "id"
  IChatSendMessage["message"] = "message"

})(IChatSendMessage || (IChatSendMessage = {}))

export let IChatSeen 

;(function(IChatSeen ) {
  IChatSeen ["sender"] = "sender"
  IChatSeen ["type"] = "type"
})(IChatSeen  || (IChatSeen = {}))


export let EChatType

;(function(EChatType) {
  EChatType["private"] = "private"
  EChatType["group"] = "group"
})(EChatType || (EChatType = {}))

