package Interface

import "github.com/gin-gonic/gin"

type Handler struct {
	// PreHook is a middleware function executed before the main handler.
	PreHook gin.HandlerFunc `json:"pre_hook,omitempty" gorm:"pre_hook"`
	// Handler is the main function that processes the request.
	Handler gin.HandlerFunc `json:"handler,omitempty" gorm:"handler"`
	// PostHook is a middleware function executed after the main handler.
	PostHook gin.HandlerFunc `json:"post_hook,omitempty" gorm:"post_hook"`
}

// AddPreHook sets the PreHook middleware for the handler.
func (h *Handler) AddPreHook(hook gin.HandlerFunc) *Handler {
	h.PreHook = hook
	return h
}

// AddHandler sets the main handler function.
func (h *Handler) AddHandler(handler gin.HandlerFunc) *Handler {
	h.Handler = handler
	return h
}

// AddPostHook sets the PostHook middleware for the handler.
func (h *Handler) AddPostHook(hook gin.HandlerFunc) *Handler {
	h.PostHook = hook
	return h
}

// Handle executes the PreHook, Handler, and PostHook in sequence.
func (h *Handler) Handle(ctx *gin.Context) {
	if h.PreHook != nil {
		h.PreHook(ctx)
	}
	h.Handler(ctx)
	if h.PostHook != nil {
		h.PostHook(ctx)
	}
}

// SimpleHandler creates a Handler with only the main handler function.
func SimpleHandler(handler gin.HandlerFunc) Handler {
	return Handler{
		Handler: handler,
	}
}
