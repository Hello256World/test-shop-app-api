package routes

import (
	"net/http"

	"github.com/Hello256World/shop-api/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CustomerHandler struct {
	customerService    *models.CustomerService
	cartProductService *models.CartProductService
}

func NewCustomerHandler(db *gorm.DB) *CustomerHandler {
	return &CustomerHandler{
		customerService:    models.NewCustomerService(db),
		cartProductService: models.NewCartProductService(db),
	}
}

func (u *CustomerHandler) getMe(c *gin.Context) {
	customer, err := u.customerService.GetById(c.GetUint64("customerId"))

	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "خطایی رخ داده است"})
		return
	}

	count, err := u.cartProductService.Count(customer.ID)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "خطا در دریافت تعداد محصولات در سبد خرید", "err": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": customer, "cart_product_count": count})
}
