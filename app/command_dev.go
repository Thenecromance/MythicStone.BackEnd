//go:build dev
// +build dev

package main

import (
	"MythicStone/global"
	"MythicStone/tools/apiUpdater"
	"MythicStone/tools/creator"
	"MythicStone/tools/plugin"
)

// when build this app to production, the dev code will be ignored
// also the build tools will be ignored too

func init() {

	global.RootCmd.AddCommand(creator.Command)

	global.RootCmd.AddCommand(apiUpdater.Command)

	global.RootCmd.AddCommand(plugin.Command)
}
