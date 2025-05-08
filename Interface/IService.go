package Interface

import "github.com/gin-gonic/gin"

type Service interface {
	RegisterRoutes(group *gin.RouterGroup)
}
