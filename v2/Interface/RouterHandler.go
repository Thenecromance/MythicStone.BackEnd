package Interface

import "github.com/gin-gonic/gin"

type Handler struct {
	PreHook  gin.HandlerFunc `json:"pre_hook,omitempty" gorm:"pre_hook"`
	Handler  gin.HandlerFunc `json:"handler,omitempty" gorm:"handler"`
	PostHook gin.HandlerFunc `json:"post_hook,omitempty" gorm:"post_hook"`
}

func (h *Handler) AddPreHook(hook gin.HandlerFunc) *Handler {
	h.PreHook = hook
	return h
}

func (h *Handler) AddHandler(handler gin.HandlerFunc) *Handler {
	h.Handler = handler
	return h
}
func (h *Handler) AddPostHook(hook gin.HandlerFunc) *Handler {
	h.PostHook = hook
	return h
}

func (h *Handler) Handle(ctx *gin.Context) {
	if h.PreHook != nil {
		h.PreHook(ctx)
	}
	h.Handler(ctx)
	if h.PostHook != nil {
		h.PostHook(ctx)
	}
}

func SimpleHandler(handler gin.HandlerFunc) Handler {
	return Handler{
		Handler: handler,
	}
}
