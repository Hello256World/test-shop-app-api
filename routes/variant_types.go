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

type VariantTypeHandler struct {
	variantTypeService *models.VariantTypeService
}

func NewVariantTypeHandler(db *gorm.DB) *VariantTypeHandler {
	return &VariantTypeHandler{
		variantTypeService: models.NewVariantTypeService(db),
	}
}

func (v *VariantTypeHandler) create(c *gin.Context) {
	var input dto.CreateVariantType

	if ok := utils.BindAndSet(c, &input); !ok {
		return
	}

	variantType := models.VariantType{
		Name:         input.Name,
		DisplayOrder: uint(input.DisplayOrder),
	}

	if err := v.variantTypeService.Create(variantType); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در ساخت نوع مشخصات محصول", "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "نوع مشخصات محصول با موفقیت ساخته شد"})
}

func (v *VariantTypeHandler) getAll(c *gin.Context) {
	variantTypes, err := v.variantTypeService.GetAll()

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "نوع مشخصات محصول", "variant types": variantTypes})
}

func (v *VariantTypeHandler) getById(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در شناسه مشخصات محصول", "error": err.Error()})
		return
	}

	variant, err := v.variantTypeService.GetByID(id)

	if err != nil {
		if strings.Contains(err.Error(), "دیتا") {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "نوع مشخصات محصول", "variant type": variant})
}

func (v *VariantTypeHandler) update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در شناسه مشخصات محصول", "error": err.Error()})
		return
	}

	variantType, err := v.variantTypeService.GetByID(id)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در دریافت مشخصات محصول", "error": err.Error()})
		return
	}

	var input dto.UpdateVariantType

	if ok := utils.BindAndSet(c, &input); !ok {
		return
	}

	now := time.Now()

	variantType.Name = input.Name
	variantType.DisplayOrder = input.DisplayOrder
	variantType.ModifiedAt = &now

	if err := v.variantTypeService.Update(*variantType); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در بروزرسانی نوع مشخصات محصول", "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "محصول با موفقیت بروز شد"})
}

func (v *VariantTypeHandler) delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در شناسه مشخصات محصول", "error": err.Error()})
		return
	}

	if err := v.variantTypeService.Delete(id); err != nil {
		if strings.Contains(err.Error(), "دیتا") {
			c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "نوع مشخصات محصول با موفقیت حذف شد"})
}
