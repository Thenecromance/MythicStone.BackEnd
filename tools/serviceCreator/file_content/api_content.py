def api_header():
    return """package api
import "MythicStone/v2/Interface"
// each service's router will be registered here
var entries = make(Interface.APIList, 0)
func List() Interface.APIList {
    return entries
}
    """