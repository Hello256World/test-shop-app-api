package dto

type CreateAddress struct {
	ReceiverName string `form:"receiver_name" binding:"required" label:"نام دریافت کننده"`
	Address      string `form:"address" binding:"required" label:"آدرس"`
	Phone        string `form:"phone" binding:"required,phone" label:"تلفن همراه"`
	NO           string `form:"no" binding:"required" label:"شماره پلاک"`
	Unit         string `form:"unit" binding:"required" label:"واحد"`
}

type UpdateAddress struct {
	ReceiverName string `form:"receiver_name" binding:"required" label:"نام دریافت کنند"`
	Address      string `form:"address" binding:"required" label:"آدرس"`
	Phone        string `form:"phone" binding:"required,phone" label:"تلفن همراه"`
	NO           string `form:"no" binding:"required" label:"شماره پلاک"`
	Unit         string `form:"unit" binding:"required" label:"واحد"`
	IsDelete     *bool  `form:"is_delete" binding:"required" label:"حذف"`
}
