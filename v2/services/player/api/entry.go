package api

import "MythicStone/v2/Interface"

var entries = make(Interface.APIList, 0)

func List() Interface.APIList {
	return entries
}
