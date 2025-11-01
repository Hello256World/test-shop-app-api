package middleware

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/Hello256World/shop-api/utils"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func ValidationErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		for _, ginErr := range c.Errors {
			if ve, ok := ginErr.Err.(validator.ValidationErrors); ok {
				out := make(map[string]string)

				var structType reflect.Type
				if v, exists := c.Get(utils.BindModelTypeKey); exists {
					if rt, ok := v.(reflect.Type); ok {
						structType = rt
					}
				}

				for _, fe := range ve {
					structFieldName := fe.StructField()
					key := fe.Field()
					label := fe.Field()

					if structType != nil && structType.Kind() == reflect.Struct {
						if f, found := structType.FieldByName(structFieldName); found {
							if jt := f.Tag.Get("json"); jt != "" {
								if i := strings.Index(jt, ","); i >= 0 {
									key = jt[:i]
								} else {
									key = jt
								}
								if key == "-" {
									key = fe.Field()
								}
							} else {
								key = fe.Field()
							}

							if l := f.Tag.Get("label"); l != "" {
								label = l
							}
						}
					}

					out[key] = customErrorMsg(fe, label)
				}

				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"errors": out})
				return
			}
		}
	}
}

func customErrorMsg(fe validator.FieldError, label string) string {
	switch fe.Tag() {
	case "required":
		return label + " نباید خالی باشد."
	case "email":
		return "فرمت " + label + " معتبر نیست."
	case "min":
		return label + " باید حداقل " + fe.Param() + " کاراکتر باشد."
	case "max":
		return label + " باید حداکثر " + fe.Param() + " کاراکتر باشد."
	case "gt":
		return label + " باید بزرگ تر " + fe.Param() + " باشد "
	case "gte":
		return label + " باید بزرگ تر یا برابر با " + fe.Param() + " باشد "
	case "phone":
		return "فرمت " + label + " معتبر نمی باشد "
	case "eqfield":
		return label + " باید با مقدار فیلد رمزعبور برابر باشد "
	default:
		return "مقدار " + label + " نامعتبر است."
	}
}
