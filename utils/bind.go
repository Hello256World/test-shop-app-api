package utils

import (
	"net/http"
	"reflect"

	"github.com/gin-gonic/gin"
)

const BindModelTypeKey = "bind_model_type"

func BindAndSet(c *gin.Context, obj interface{}) bool {
	typ := reflect.TypeOf(obj)
	if typ == nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid bind target"})
		return false
	}
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	c.Set(BindModelTypeKey, typ)

	if err := c.ShouldBind(obj); err != nil {
		c.Error(err)
		return false
	}
	return true
}
