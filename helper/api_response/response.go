//go:build gin
// +build gin

package api_response

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type Content map[string]any

type Response struct {
	Input   any
	Service any
	Method  string

	*gin.Context
	Content
}

func New(ctx *gin.Context) *Response {
	return &Response{
		Context: ctx,
		Content: make(Content),
	}
}

func (r *Response) Bind(object any, methods ...binding.Binding) *Response {
	if len(methods) == 0 {
		if err := r.ShouldBind(object); err != nil {
			r.JSON(400, Content{"error": "Invalid parameters"})
			r.Abort()
		}
	} else {
		if err := r.ShouldBindWith(object, methods[0]); err != nil {
			r.JSON(400, Content{"error": "Invalid parameters"})
			r.Abort()
		}
	}

	return r
}
func (r *Response) BindHandler(handler any, methodName string) *Response {
	r.Service = handler
	r.Method = methodName
	return r
}

func (r *Response) Build() {

	/*
		 	method := reflect.ValueOf(r.Handler).MethodByName(r.Method)

			(r.Handler.(func(ctx context.Context, name string, realm string) any))(r.Context, r.Input.(string), r.Input.(string))
	*/
}

/*
func (r *Response) Succss() {
	r.JSON(200, r.Content)
}

func (r *Response) NotFound() {
	r.JSON(404, r.Content)
}
func (r *Response) BadRequest() {
	r.JSON(400, r.Content)
}

func (r *Response) InternalServerError() {
	r.JSON(500, r.Content)
}
func (r *Response) Unauthorized() {
	r.JSON(401, r.Content)
}
func (r *Response) Forbidden() {
	r.JSON(403, r.Content)
}
*/
