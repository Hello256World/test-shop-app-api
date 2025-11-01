package dto

type CreateVariantType struct {
	Name         string `form:"name" binding:"required" label:"نام"`
	DisplayOrder int    `form:"display_order" binding:"required,gt=0" label:"ترتیب نمایش"`
}

type UpdateVariantType struct {
	Name         string `form:"name" label:"نام"`
	DisplayOrder uint   `form:"display_order" binding:"omitempty,gt=0" label:"ترتیب نمایش"`
}

type CreateVariantValue struct {
	VariantTypeID uint64 `form:"variant_type_id" binding:"required" label:"شناسه تایپ مشخصه"`
	Value         string `form:"value" binding:"required" label:"مقدار مشحصه"`
	DisplayOrder  uint   `form:"display_order" binding:"required,gt=0" label:"ترتیب نمایش"`
}

type UpdateVariantValue struct {
	VariantTypeID uint64 `form:"variant_type_id" label:"شناسه تایپ مشخصه"`
	Value         string `form:"value" label:"مقدار مشخصه"`
	DisplayOrder  uint   `form:"display_order" binding:"omitempty,gt=0" label:"ترتیب نمایش"`
}

type CreateProductVariant struct {
	Price           float64  `form:"price" binding:"required,gt=0" label:"قیمت"`
	StockQuantity   int      `form:"stock_quantity" binding:"required,gte=0" label:"تعداد موجودیت"`
	ShipmentWeight  float64  `form:"shipment_weight" binding:"required,gt=0" label:"وزن محصول"`
	VariantValueIDs []uint64 `form:"variant_value_ids" binding:"required" label:"شناسه مقدار های مشخصه"`
}

type AdminProductVariant struct {
	ID             uint64  `json:"id" label:"شناسه"`
	SKU            string  `json:"sku" label:"شناسه کالا"`
	Price          float64 `json:"price" label:"قیمت"`
	StockQuantity  int     `json:"stock" label:"تعداد موجودیت"`
	ShipmentWeight float64 `json:"shipment_weight" label:"وزن محصول"`
	Values         []struct {
		VariantType  string `json:"variant_type" label:"شناسه تایپ مشخصه"`
		VariantValue string `json:"variant_value" label:"شناسه مقدار مشخصه"`
	} `json:"values" label:"لیست شناسه ها"`
}

type UpdateProductVariant struct {
	Price           float64  `form:"price" binding:"omitempty,gt=0" label:"قیمت"`
	StockQuantity   int      `form:"stock_quantity" binding:"omitempty,gte=0" label:"تعداد موجودیت"`
	ShipmentWeight  float64  `form:"shipment_weight" binding:"omitempty,gt=0" label:"وزن محصول"`
	VariantValueIDs []uint64 `form:"variant_value_ids" label:"شناسه مقدار های مشخصه"`
}
