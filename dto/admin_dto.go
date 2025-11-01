package dto

type CreateAdmin struct {
	Username        string `json:"username" form:"username" binding:"required" label:"نام کاربری"`
	Password        string `json:"password" form:"password" binding:"required" label:"رمز عبور"`
	ConfirmPassword string `json:"confirm_password" form:"confirm_password" binding:"required,eqfield=Password" label:"تایید رمز عبور"`
	Phone           string `json:"phone" form:"phone" binding:"required,phone" label:"تلفن همراه"`
}

type AdminSignin struct {
	Username string `json:"username" form:"username" binding:"required" label:"نام کاربری"`
	Password string `json:"password" form:"password" binding:"required" label:"رمز عبور"`
}

type AdminUpdate struct {
	Username        string `form:"username" binding:"required" label:"نام کاربری"`
	Password        string `form:"password" binding:"required" label:"رمز عبور"`
	ConfirmPassword string `form:"confirm_password" binding:"required,eqfield=Password" label:"تایید رمز عبور"`
	Phone           string `form:"phone" binding:"required,phone" label:"تلفن همراه"`
	IsActive        *bool  `form:"is_active" binding:"required" label:"فعال"`
	IsDelete        *bool  `form:"is_delete" binding:"required" label:"حذف"`
}
