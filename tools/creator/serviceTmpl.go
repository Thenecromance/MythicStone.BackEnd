//go:build dev
// +build dev

package creator

var serviceTmpl = `// Path: {{.PackageName}}
package {{.PackageName}}service
import "context"

type Service struct {
}

func (s *Service) onStart(ctx context.Context) error {
	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

func New() *Service {
	return &Service{}
}
`

var fx_entry_tmpl = `//go:build fx
//+build fx
// Path: {{.Path}}
package {{.PackageName}}service

import (
	"MythicStone/global"
	"go.uber.org/fx"
)

func init() {
	global.Providers = append(global.Providers, fx.Provide(FxNew)) //auto reigster dependency

	// if this service don't need to be triggered by yourself, comment this line
	global.Invokers = append(global.Invokers, fx.Invoke(Invoker))
}

type Params struct {
	fx.In
	Lc        fx.Lifecycle
	/* add what you need in here */
}


type Result struct {
	fx.Out
	Service *Service
}

func FxNew(p Params) (Result, error) {
	s := New()
	p.Lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:  s.onStop,
	})
	return Result{Service: s}, nil
}

`
var fx_invoker_tmpl = `
//go:build fx
//+build fx
// Path: {{.Path}}

package {{.PackageName}}service

func Invoker( s *Service) {
}
`

var gin_handler_tmpl = `
//go:build gin
//+build gin
// Path: {{.Path}}

package {{.PackageName}}service
import "github.com/gin-gonic/gin"

// Add gin Handle function here

func (s *Service)ginHandlerDemo(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Hello World",
	})
}
`

var gin_routes_tmpl = `
//go:build gin
//+build gin
// Path: {{.Path}}
package {{.PackageName}}service

import (
	"MythicStone/model/sys_models"
)

func (s *Service) Handlers() []sys_models.Handlers {
	handlers := []sys_models.Handlers{
		/*{
			Method:  "GET",
			Path:    "/path",
			Handler: s.yourApiHandler,
		},*/
	}

	return handlers
}
`

var service_import_tmpl = `
package {{.PackageName}}service

//-----------------------------------------------------------------
//
// when you want to auto load this service, place this file in the app folder 
//
//-----------------------------------------------------------------

var(
_ = (*{{.PackageName}}service.Service)(nil)
)
`

var file_tmpl = map[string]string{
	"service.go":     serviceTmpl,
	"fx_entry.go":    fx_entry_tmpl,
	"fx_invoker.go":  fx_invoker_tmpl,
	"gin_handler.go": gin_handler_tmpl,
	"gin_routes.go":  gin_routes_tmpl,
}
