package routes

import (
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

type VariantValueHandler struct {
	variantValueService *models.VariantValueService
}

func NewVariantValueHandler(db *gorm.DB) *VariantValueHandler {
	return &VariantValueHandler{
		variantValueService: models.NewVariantValueService(db),
	}
}

func (v *VariantValueHandler) getAll(c *gin.Context) {
	values, err := v.variantValueService.GetAll()

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در دریافت مقادیر مشخصات محصول", "error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"message": "مقادیر مشخصات محصول", "variant values": values})
}

func (v *VariantValueHandler) getById(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در شناسه مقدار مشخصات محصول", "error": err.Error()})
		return
	}

	value, err := v.variantValueService.GetByID(id)

	if err != nil {
		if strings.Contains(err.Error(), "دیتا") {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "مقدار مشخصات محصول", "variant value": value})
}

func (v *VariantValueHandler) create(c *gin.Context) {
	var input dto.CreateVariantValue

	if ok := utils.BindAndSet(c, &input); !ok {
		return
	}

	value := models.VariantValue{
		VariantTypeID: input.VariantTypeID,
		Value:         input.Value,
		DisplayOrder:  input.DisplayOrder,
	}

	if err := v.variantValueService.Create(value); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در ساخت مقدار مشخصات محصول", "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "مشخصات محصول با موفقیت اضافه شد"})
}

func (v *VariantValueHandler) update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در شناسه مقدار مشخصات محصول", "error": err.Error()})
		return
	}

	var input dto.UpdateVariantValue

	if ok := utils.BindAndSet(c, &input); !ok {
		return
	}

	value, err := v.variantValueService.GetByID(id)

	if err != nil {
		if strings.Contains(err.Error(), "دیتا") {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()

	value.DisplayOrder = input.DisplayOrder
	value.Value = input.Value
	value.ModifiedAt = &now
	value.VariantTypeID = input.VariantTypeID

	if err := v.variantValueService.Update(value); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در بروزرسانی مقدار مشخصات محصول", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "مقدار مشخصات محصول با موفقیت بروز شد"})
}

func (v *VariantValueHandler) delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در شناسه مقدار مشخصات محصول", "error": err.Error()})
		return
	}

	if err := v.variantValueService.Delete(id); err != nil {
		if strings.Contains(err.Error(), "دیتا") {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "مقدار مشخصات محصول با موفقیت حذف شد"})
}
