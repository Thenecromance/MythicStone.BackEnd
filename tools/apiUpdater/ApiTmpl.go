package apiUpdater

var apiTmpl = `package blizzardModule
import (
	"context"
	"fmt"
)
type {{.ApiGroupName}} struct {}

{{range .Apis}} 
//{{.Name}} {{.Description}}
{{ if .Params}}{{range .Params}}//@{{.Name}}:{{.Description}} 
{{end}}{{end}}
func ({{$.ApiGroupName}}) {{ .Name }}(ctx context.Context {{ if .Params}} ,
	{{range .Params}}{{.Name}} {{.Type}},{{end}}
{{end}}) []byte {
	path := "{{.Path}}"
	nspc := "{{.NameSpace}}"
	return requestHandler(ctx, path, nspc)
}
{{end}}
`
