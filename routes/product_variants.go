package routes

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Hello256World/shop-api/dto"
	"github.com/Hello256World/shop-api/models"
	"github.com/Hello256World/shop-api/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductVariantHandler struct {
	modelService               *models.ModelService
	productService             *models.ProductService
	variantValueService        *models.VariantValueService
	productVariantService      *models.ProductVariantService
	productVariantValueService *models.ProductVariantValueService
}

func NewProductVariantHandler(db *gorm.DB) *ProductVariantHandler {
	return &ProductVariantHandler{
		modelService:               models.NewModelSerivce(db),
		productService:             models.NewProductService(db),
		variantValueService:        models.NewVariantValueService(db),
		productVariantService:      models.NewProductVariantService(db),
		productVariantValueService: models.NewProductVariantValueService(db),
	}
}

func (p *ProductVariantHandler) create(c *gin.Context) {
	productId, err := strconv.ParseUint(c.Param("productId"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در شناسه محصول"})
		return
	}

	product, err := p.productService.GetById(productId)

	if err != nil {
		if strings.Contains(err.Error(), "دیتا") {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	var input dto.CreateProductVariant

	if ok := utils.BindAndSet(c, &input); !ok {
		return
	}

	values, err := p.variantValueService.GetByIDs(input.VariantValueIDs...)

	if err != nil {
		if strings.Contains(err.Error(), "مشخصات") {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	var valuesName []string

	for _, val := range *values {
		valuesName = append(valuesName, val.Value)
	}

	tx := p.modelService.BeginTransaction()
	defer tx.Rollback()

	productVariant := models.ProductVariant{
		ProductID:      productId,
		SKU:            utils.GenerateSKU(product.Name, valuesName...),
		Price:          input.Price,
		StockQuantity:  input.StockQuantity,
		ShipmentWeight: input.ShipmentWeight,
	}

	if err := tx.Create(&productVariant).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در ساخت مشخصات محصول", "error": err.Error()})
		return
	}

	for _, val := range *values {
		productVariantValue := models.ProductVariantValue{
			ProductVariantID: productVariant.ID,
			VariantValueID:   val.ID,
		}

		if err := tx.Create(&productVariantValue).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در ساخت مقدار مشخصات محصول", "error": err.Error()})
			return
		}
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در ساخت مشخصات محصول", "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "مشخصات محصول با موفقیت به محصول اضافه شد"})
}

func (p *ProductVariantHandler) getAll(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("productId"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در شناسه محصول"})
		return
	}

	if _, err := p.productService.GetById(id); err != nil {
		if strings.Contains(err.Error(), "دیتا") {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	myProductVariants, err := p.productVariantService.GetByProductID(id)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در پیدا کردن مشخصات محصول", "error": err.Error()})
		return
	}

	var productVariants []dto.AdminProductVariant

	for _, val := range *myProductVariants {
		var productVariant dto.AdminProductVariant

		productVariant.ID = val.ID
		productVariant.Price = val.Price
		productVariant.SKU = val.SKU
		productVariant.StockQuantity = val.StockQuantity
		productVariant.ShipmentWeight = val.ShipmentWeight

		for _, variant := range val.ProductVariantValues {
			variantValue, err := p.variantValueService.GetByID(variant.VariantValueID)

			if err != nil {
				if strings.Contains(err.Error(), "دیتا") {
					c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
					return
				}

				c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
				return
			}

			productVariant.Values = append(productVariant.Values, struct {
				VariantType  string "json:\"variant_type\" label:\"شناسه تایپ مشخصه\""
				VariantValue string "json:\"variant_value\" label:\"شناسه مقدار مشخصه\""
			}{VariantType: variantValue.VariantType.Name, VariantValue: variantValue.Value})
		}

		productVariants = append(productVariants, productVariant)
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("مشخصات محصول آی دی %v", id), "product_variants": productVariants})
}

func (p *ProductVariantHandler) delete(c *gin.Context) {
	productId, err := strconv.ParseUint(c.Param("productId"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در شناسه محصول"})
		return
	}

	productVariantId, err := strconv.ParseUint(c.Param("variantId"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در شناسه مشخصات محصول"})
		return
	}

	if _, err = p.productService.GetById(productId); err != nil {
		if strings.Contains(err.Error(), "دیتا") {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	productVariant, err := p.productVariantService.GetByID(productVariantId)

	if err != nil {
		if strings.Contains(err.Error(), "دیتا") {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if productVariant.ProductID != productId {
		c.JSON(http.StatusBadRequest, gin.H{"message": "این عملیات غیرمجاز است"})
		return
	}

	if err := p.productVariantService.Delete(productVariantId); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "مشخصات محصول با موفقیت حذف شد"})
}

func (p *ProductVariantHandler) update(c *gin.Context) {
	productId, err := strconv.ParseUint(c.Param("productId"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در شناسه محصول"})
		return
	}

	productVariantId, err := strconv.ParseUint(c.Param("variantId"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در شناسه مشخصات محصول"})
		return
	}

	product, err := p.productService.GetById(productId)

	if err != nil {
		if strings.Contains(err.Error(), "دیتا") {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	productVariant, err := p.productVariantService.GetByIDWithValues(productVariantId)

	if err != nil {
		if strings.Contains(err.Error(), "دیتا") {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if productVariant.ProductID != productId {
		c.JSON(http.StatusBadRequest, gin.H{"message": "این عملیات غیرمجاز است"})
		return
	}

	var input dto.UpdateProductVariant

	if ok := utils.BindAndSet(c, &input); !ok {
		return
	}

	now := time.Now()

	if len(input.VariantValueIDs) == 0 {

		productVariant.Price = input.Price
		productVariant.StockQuantity = input.StockQuantity
		productVariant.ModifiedAt = &now
		productVariant.ShipmentWeight = input.ShipmentWeight

		if err := p.productVariantService.Update(productVariant); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در بروزرسانی مشخصات محصول"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "مشخصات محصول با موفقیت بروزرسانی شد"})
		return
	}

	tx := p.modelService.BeginTransaction()
	defer tx.Rollback()

	var variantValueIds []uint64
	var newVariantValues []string

	for _, val := range input.VariantValueIDs {
		variantValueIds = append(variantValueIds, val)
	}

	for _, val := range productVariant.ProductVariantValues {
		variantValueIds = append(variantValueIds, val.VariantValueID)
	}

	variantValues, err := p.variantValueService.GetByIDs(variantValueIds...)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	for _, val := range *variantValues {
		newVariantValues = append(newVariantValues, val.Value)
	}

	newSKU := utils.GenerateSKU(product.Name, newVariantValues...)

	productVariant.Price = input.Price
	productVariant.StockQuantity = input.StockQuantity
	productVariant.ModifiedAt = &now
	productVariant.ShipmentWeight = input.ShipmentWeight
	productVariant.SKU = newSKU

	if err := tx.Updates(productVariant).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در بروزرسانی مشخصات محصول"})
		return
	}

	for _, val := range input.VariantValueIDs {
		newProductVariantValue := models.ProductVariantValue{
			ProductVariantID: productVariantId,
			VariantValueID:   val,
		}

		if err := tx.Create(&newProductVariantValue).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در بروزرسانی مشخصات محصول"})
			return
		}
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در ذخیره بروزرسانی محصولات", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "مشخصات محصول با موفقیت بروزرسانی شد"})
}
