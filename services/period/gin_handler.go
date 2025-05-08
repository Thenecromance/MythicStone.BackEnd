// Path: ../services/period/gin_handler.go
package periodservice
import "github.com/gin-gonic/gin"

// Add gin Handle function here

func (s *Service)ginHandlerDemo(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Hello World",
	})
}
