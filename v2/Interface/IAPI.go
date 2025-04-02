package Interface

import "github.com/gin-gonic/gin"

// IAPI is the interface for API struct
type IAPI interface {
	Path() string
	Method() string
	Handle() gin.HandlerFunc
	SetStatus(status bool)
}

type APIList = []IAPI
