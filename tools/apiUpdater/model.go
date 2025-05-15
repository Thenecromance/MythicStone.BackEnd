package apiUpdater

import "strings"

type ApiGroup struct {
	ApiGroupName string `json:"name"`    // just like "Achievement API"
	Apis         []*Api `json:"methods"` // just like "Achievement API"
}

func (ap *ApiGroup) fixed() {
	fixedName := ap.ApiGroupName[:len(ap.ApiGroupName)-4]
	fixedName = strings.ReplaceAll(fixedName, " ", "")
	ap.ApiGroupName = fixedName
	for i := 0; i < len(ap.Apis); i++ {
		ap.Apis[i].fixed()
	}

}

type Api struct {
	Name        string        `json:"name"`        // just like "Achievement API"
	Description string        `json:"description"` // what this api do
	Path        string        `json:"path"`        // just like "/wow/achievement"
	Method      string        `json:"method"`      // just like "GET"
	Params      []*Parameters `json:"parameters"`  // just like "id"
	NameSpace   string        `json:"-"`           // the real place which will write to api file
}

func (a *Api) fixed() {
	a.Name = strings.ReplaceAll(a.Name, " ", "") // Remove spaces
	a.Description = a.Name + " " + a.Description

	if strings.Contains(a.Path, "data/wow/") {
		a.Path = strings.ReplaceAll(a.Path, "data/wow/", "") // Remove slashes
	}

	var filtered []*Parameters
	for _, p := range a.Params {
		if strings.Contains(p.Name, "locale") {
			continue
		} else if strings.Contains(p.Name, "namespace") {
			a.NameSpace = strings.Split(p.DefaultValue.(string), "-")[0] // just need this api is static or dynamic
		} else {
			filtered = append(filtered, p)
		}
	}
	a.Params = filtered

	for i := 0; i < len(a.Params); i++ {

		a.Params[i].fixed()
	}
}

type Parameters struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Type         string `json:"type"`
	Required     bool   `json:"required"`
	DefaultValue any    `json:"defaultValue"`
}

func (p *Parameters) fixed() {
	p.Name = strings.ReplaceAll(p.Name, "{", "") // remove
	p.Name = strings.ReplaceAll(p.Name, "}", "")

	// todo: parse Type to support golang types
	switch p.Type {
	case "integer":
		p.Type = "int"
	}
	// todo: fix the DefaultValue ( which just like static-us or dynamic-us)
}
