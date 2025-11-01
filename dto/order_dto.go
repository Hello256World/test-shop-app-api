package dto

import "github.com/Hello256World/shop-api/models"

type CreateOrder struct {
	AddressID   uint64  `form:"address_id" json:"address_id" binding:"required" label:"شناسه آدرس"`
	Description *string `form:"description" json:"description" label:"توضیحات"`
}

type OrderPaymentUpdate struct {
	Authority string `form:"authority" binding:"required" label:"شناسه پرداخت"`
	Status    string `form:"status" binding:"required" label:"وضعیت سفارش"`
}

type UpdateOrder struct {
	CustomerName    string             `form:"customer_name" binding:"required" label:"نام مشتری"`
	Phone           string             `form:"phone" binding:"required,phone" label:"تلفن همراه"`
	Description     *string            `form:"description" label:"توضیحات"`
	Weight          *float64           `form:"weight" binding:"required,gt=0" label:"وزن مرسوله"`
	DeliverMethod   string             `form:"deliver_method" binding:"required" label:"روش ارسال"`
	RejectionReason *string            `form:"rejection_reason" label:"دلیل لغو"`
	TotalAmount     *float64           `form:"total_amount" binding:"required,gt=0" label:"مبلغ کل"`
	DeliveryAddress string             `form:"delivery_address" binding:"required" label:"آدرس گیرنده"`
	Status          models.OrderStatus `form:"status" binding:"required" label:"وضعیت سفارش"`
}
