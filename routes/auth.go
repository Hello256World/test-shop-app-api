package routes

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/Hello256World/shop-api/database"
	"github.com/Hello256World/shop-api/dto"
	"github.com/Hello256World/shop-api/models"
	"github.com/Hello256World/shop-api/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthHandler struct {
	customerService *models.CustomerService
	cartService     *models.CartService
}

func NewAuthHandler(db *gorm.DB) *AuthHandler {
	return &AuthHandler{
		customerService: models.NewCustomerService(db),
		cartService:     models.NewCartService(db),
	}
}

// @Summary Customer Sign up
// @Description Customer Sign In
// @Tags Auth
// @Accept mpfd
// @Produce json
// @Param signup formData dto.CustomerSignup true "signup Input"
// @Router /public/signup [post]
func (a *AuthHandler) signup(c *gin.Context) {
	var inputCustomer dto.CustomerSignup

	if ok := utils.BindAndSet(c, &inputCustomer); !ok {
		return
	}

	_, err := a.customerService.GetByPhone(inputCustomer.Phone)

	if err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "کاربر دیگری با این تلفن همراه وجود دارد"})
		return
	}

	customer := models.Customer{
		Fullname: inputCustomer.FullName,
		Phone:    inputCustomer.Phone,
	}

	if err := a.customerService.Create(&customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if err := a.cartService.Create(&models.Cart{
		CustomerID: customer.ID,
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "شما با موفقیت ثبت نام کردید"})
}

// @Summary OTP
// @Description Send OTP to Customer
// @Tags Auth
// @Accept mpfd
// @Produce json
// @Param otp formData dto.Otp true "otp Input"
// @Router /public/otp [post]
func (a *AuthHandler) otp(c *gin.Context) {
	var request dto.Otp

	if ok := utils.BindAndSet(c, &request); !ok {
		return
	}

	if pass := database.RDB.Get(context.Background(), request.Phone).Val(); pass != "" {
		// todo : send this pass to user again
		c.JSON(http.StatusOK, gin.H{"message": "رمز عبور موقت دوباره برای شما ارسال شد", "password": pass})
		return
	}

	customer, err := a.customerService.GetByPhone(request.Phone)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	pass := r.Intn(999999-111111) + 111111

	phoneKey := fmt.Sprintf("%v", customer.Phone)

	err = database.RDB.Set(context.Background(), phoneKey, pass, 6*time.Minute).Err()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	// todo : send password to the phone number

	c.JSON(http.StatusOK, gin.H{"message": "رمز عبور به تلفن همراه شما ارسال شد", "password": database.RDB.Get(context.Background(), phoneKey).Val()})
}

// @Summary Customer Sign in
// @Description Customer Sign Up
// @Tags Auth
// @Accept mpfd
// @Produce json
// @Param signin formData dto.CustomerSignin true "signin Input"
// @Router /public/signin [post]
func (a *AuthHandler) signin(c *gin.Context) {
	var input dto.CustomerSignin

	if ok := utils.BindAndSet(c, &input); !ok {
		return
	}

	tempPass := database.RDB.Get(context.Background(), input.Phone).Val()

	if tempPass != input.Password {
		c.JSON(http.StatusBadRequest, gin.H{"message": "رمز عبور شما نامعتبر است"})
		return
	}

	customer, err := a.customerService.GetByPhone(input.Phone)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	token, err := utils.CreateToken("Customer", customer.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "شما با موفقیت وارد شدید", "token": token})
}
