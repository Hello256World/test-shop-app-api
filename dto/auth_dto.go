package dto

type CustomerSignup struct {
	FullName string `form:"fullname" json:"fullname" binding:"required" label:"نام و نام خانوادگی"`
	Phone    string `form:"phone" json:"phone" binding:"required,phone" label:"تلفن همراه"`
}

type Otp struct {
	Phone string `json:"phone" form:"phone" binding:"required,phone" label:"تلفن همراه"`
}

type CustomerSignin struct {
	Phone    string `json:"phone" form:"phone" binding:"required,phone" label:"تلفن همراه"`
	Password string `json:"password" form:"password" bining:"required" label:"رمز عبور"`
}
