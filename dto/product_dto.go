package dto

import "mime/multipart"

type CreateCartProduct struct {
	ProductVariantID uint64 `form:"product_id" binding:"required" label:"شناسه محصول"`
	Quantity         *int   `form:"quantity" binding:"required,gt=0" label:"تعداد"`
}

type CreateImageProduct struct {
	Image    *multipart.FileHeader `form:"file" binding:"required" label:"تصویر"`
	Priority *int                  `form:"priority" binding:"required,gte=0" label:"اولویت نمایش"`
}

type UpdateImageProduct struct {
	Image    *multipart.FileHeader `form:"file" label:"تصویر محصول"`
	Priority int                   `form:"priority" binding:"required,gte=0" label:"اولویت نمایش"`
	IsActive *bool                 `form:"is_active" binding:"required" label:"فعال"`
	IsDelete *bool                 `form:"is_delete" binding:"required" label:"حذف"`
}

type CreateProduct struct {
	Name        string                `json:"name" form:"name" binding:"required" label:"نام محصول"`
	Description *string               `json:"description" form:"description" label:"توضیحات"`
	File        *multipart.FileHeader `json:"file" form:"file" binding:"required" label:"تصویر محصول"`
}

type UpdateProduct struct {
	Name        string                `json:"name" form:"name" binding:"required" label:"نام محصول"`
	Description *string               `json:"description" form:"description" label:"توضیحات"`
	Thumbnail   *multipart.FileHeader `json:"file" form:"file" label:"تصویر محصول"`
	IsActive    *bool                 `json:"is_active" form:"is_active" label:"فعال"`
}
