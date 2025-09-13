export let ENotificationType

;(function(ENotificationType) {
  ENotificationType["follow"] = "follow"
  ENotificationType["event"] = "event"
  ENotificationType["invite"] = "invite"
  ENotificationType["request"] = "request"
  ENotificationType["followresponse"] = "followresponse"
  ENotificationType["messagePrivate"] = "messagePrivate"
  ENotificationType["messageGroup"] = "messageGroup"
})(ENotificationType || (ENotificationType = {}))

export let EGroupNotificationType

;(function(EGroupNotificationType) {
  EGroupNotificationType["request"] = "request"
  EGroupNotificationType["invite"] = "invite"
})(EGroupNotificationType || (EGroupNotificationType = {}))

export let EMessageType

;(function(EMessageType) {
  EMessageType["private"] = "messagePrivate"
  EMessageType["group"] = "messageGroup"
})(EMessageType || (EMessageType = {}))
