package creator

var serviceTmpl = `// Path: {{.PackageName}}
package {{.PackageName}}service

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

var fx_entry_tmpl = `// Path: {{.Path}}
package {{.PackageName}}service

import (
	"context"
	"go.uber.org/fx"
)

func FxNew(lc fx.Lifecycle,
	/*
	add dependencies here
	*/
) *Service {
	s := New()
	lc.Append(fx.Hook{
		OnStart: s.onStart,
		OnStop:s.onStop,
	})
	return s
}
`
var fx_invoker_tmpl = `// Path: {{.Path}}
package {{.PackageName}}service
import (
	"MythicStone/engine"
)

func Invoker( s *Service) {
}
`

var gin_handler_tmpl = `// Path: {{.Path}}
package {{.PackageName}}service
import "github.com/gin-gonic/gin"

// Add gin Handle function here
`

var gin_routes_tmpl = `// Path: {{.Path}}
package {{.PackageName}}service

import (
	"MythicStone/models/sys_models"
)

func (s *Service) Handlers() []sys_models.Handlers {
	handlers := []sys_models.Handlers{
		/*{
			Method:  "GET",
			Path:    "/v1/api/:realm/:name",
			Handler: s.GetPlayer,
		},
		{
			Method:  "POST",
			Path:    "/v1/api/equipment",
			Handler: s.GetEquipment,
		},*/
	}

	return handlers
}
`

var file_tmpl = map[string]string{
	"service.go":     serviceTmpl,
	"fx_entry.go":    fx_entry_tmpl,
	"fx_invoker.go":  fx_invoker_tmpl,
	"gin_handler.go": gin_handler_tmpl,
	"gin_routes.go":  gin_routes_tmpl,
}
