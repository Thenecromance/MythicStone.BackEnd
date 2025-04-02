package core

import "context"

type Context struct {
	context.Context

	Keys map[string]any
}

func (c *Context) Set(key string, value any) {
	c.Keys[key] = value
}

func (c *Context) Get(key string) any {
	return c.Keys[key]
}

func NewContext() *Context {
	return &Context{
		Context: context.Background(),
		Keys:    make(map[string]any),
	}
}
