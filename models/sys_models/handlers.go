//go:build gin
// +build gin

package sys_models

import "github.com/gin-gonic/gin"

type Handlers struct {
	Method  string
	Path    string
	Handler gin.HandlerFunc /* any*/
}

//	type RouterGroup struct {
//		Prefix      string
//		Middlewares []gin.HandlerFunc
//		Routes      []Handlers
//	}

type Route struct {
	Path               string          `json:"path,omitempty"  yaml:"path"`                                // Relative path for the route, e.g., "/users"
	RequiredMiddleWare []string        `json:"required_middle_ware,omitempty" yaml:"required_middle_ware"` // List of middlewares required for this route (e.g., "auth", "logging")
	Method             string          `json:"method,omitempty" yaml:"method"`                             // HTTP method for the route (e.g., "GET", "POST", "PUT", "DELETE")
	Handler            string          `json:"handler,omitempty" yaml:"handler"`                           // Name of the handler function to be called for this route
	HandlerFunc        gin.HandlerFunc `json:"-" yaml:"-"`                                                 // Actual handler function for the route, can be nil if only Handler is set
}
