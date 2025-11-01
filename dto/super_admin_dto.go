package dto

type SuperAdminSignin struct {
	Username string `json:"username" form:"username" binding:"required" label:"نام کاربری"`
	Password string `json:"password" form:"password" binding:"required" label:"رمز عبور"`
}
