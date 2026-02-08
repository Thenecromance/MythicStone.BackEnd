package plugin

var dbTmpl = `
_G.Mythic_Stone_DB = {
{{range $serverName, $tables := .Tables}}
	["{{$serverName}}"] = { load = function() return {
		{{range $tables}}["{{.Name}}"] = { {{.Current}}, {{.Top}} },
{{end}}
	} end },
{{end}}
}
`
