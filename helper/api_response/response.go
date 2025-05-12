//go:build gin
// +build gin

package api_response

import (
	"github.com/gin-gonic/gin"
)

type Response struct {
	*gin.Context
	Content map[string]any
}

func New(ctx *gin.Context) *Response {
	return &Response{
		Context: ctx,
		Content: make(map[string]any),
	}
}

func (r *Response) ResponseError(code int, msg string) {
	r.Content = make(map[string]any)
	r.Content["error"] = msg
	r.JSON(code, r.Content)
}

func (r *Response) Success() {
	r.JSON(200, r.Content)
}

func (r *Response) NotFound() {
	r.ResponseError(404, "operation not found")
}
func (r *Response) BadRequest() {
	//r.JSON(400, r.Content)
	r.ResponseError(400, "bad request")
}

func (r *Response) InternalServerError() {
	//r.JSON(500, r.Content)
	r.ResponseError(500, "internal server error")
}
func (r *Response) Unauthorized() {
	//r.JSON(401, r.Content)
	r.ResponseError(401, "user unauthorized")
}
func (r *Response) Forbidden() {
	//r.JSON(403, r.Content)
	r.ResponseError(403, "you are not allowed to access this resource")
}
