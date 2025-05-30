//go:build gin
// +build gin

package sys_models

import "github.com/gin-gonic/gin"

type Handlers struct {
	Method  string
	Path    string
	Handler gin.HandlerFunc /* any*/
}

type RouterGroup struct {
	Prefix      string
	Middlewares []gin.HandlerFunc
	Routes      []Handlers
}
