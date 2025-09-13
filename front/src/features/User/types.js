
export let ILoginForm

;(function(ILoginForm) {
  ILoginForm["credentials"] = "credentials"
  ILoginForm["password"] = "password"
})(ILoginForm || (ILoginForm = {}))


export let IRegistrationForm

;(function(IRegistrationForm) {
  IRegistrationForm["username"] = "username"
  IRegistrationForm["password"] = "password"
  IRegistrationForm["email"] = "email"
  IRegistrationForm["firstName"] = "firstName"
  IRegistrationForm["lastName"] = "lastName"
  IRegistrationForm["birthday"] = "birthday"
  IRegistrationForm["nickname"] = "nickname"
  IRegistrationForm["aboutMe"] = "aboutMe"
  IRegistrationForm["image"] = "image"

})(IRegistrationForm || (IRegistrationForm = {}))


  export let IAuthResponse

  ;(function(IAuthResponse) {
    IAuthResponse["id"] = "id"
    IAuthResponse["userName"] = "userName"
    IAuthResponse["success"] = "success"
    IAuthResponse["message"] = "message"

  })(IAuthResponse || (IAuthResponse = {}))


  export let ISessionValid

  ;(function(ISessionValid) {
    ISessionValid["id"] = "id"
    ISessionValid["userName"] = "userName"

  })(ISessionValid || (ISessionValid = {}))
  
  