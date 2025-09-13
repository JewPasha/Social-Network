export let EPostVisibility

;(function(EPostVisibility) {
  EPostVisibility["public"] = "public"
  EPostVisibility["selected"] = "selected"
  EPostVisibility["private"] = "private"
})(EPostVisibility || (EPostVisibility = {}))

export let EPostType

;(function(EPostType) {
  EPostType["post"] = "post"
  EPostType["comment"] = "comment"
})(EPostType || (EPostType = {}))
