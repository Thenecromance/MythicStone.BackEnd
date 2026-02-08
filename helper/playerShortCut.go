package helper

import "strings"

func BuildPlayerShortCut(name, realm string) string {
	var builder strings.Builder
	builder.WriteString("character:")
	builder.WriteString(name)
	builder.WriteString("-")
	builder.WriteString(realm)
	return builder.String()
	//return name + "_" + realm
}
