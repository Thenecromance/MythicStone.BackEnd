//go:build dev
// +build dev

package main

import (
	"MythicStone/global"
	"MythicStone/tools/apiUpdater"
	"MythicStone/tools/creator"
)

func init() {

	global.RootCmd.AddCommand(creator.Command)

	global.RootCmd.AddCommand(apiUpdater.Command)
}
