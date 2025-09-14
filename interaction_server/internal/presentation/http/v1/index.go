package v1

import (
	"github.com/Amrakk/RakStage-Server/interaction_server/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// V1 -.
type V1 struct {
	l logger.Interface
	v *validator.Validate
	//
}

// NewV1 creates new V1 controller
func NewV1(l logger.Interface) *V1 {
	return &V1{
		l: l,
		v: validator.New(),
	}
}

func (r *V1) RegisterRoutes(api *gin.RouterGroup) {
	api.GET("/",
		func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "Welcome to RakStage Interaction Server API v1",
			})
		})
}
