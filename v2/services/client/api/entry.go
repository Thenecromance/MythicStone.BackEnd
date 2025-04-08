
package api
        
import "MythicStone/v2/Interface"
        
// each service's router will be registered here
var entries = make(Interface.APIList, 0)
        
/// all registered api will be returned from here
func List() Interface.APIList {
    return entries
}
        