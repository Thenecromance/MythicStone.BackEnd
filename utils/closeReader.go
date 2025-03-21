package utils

import (
	"MythicStone/utils/log"
	"io"
)

func CloseReader(rc io.ReadCloser) {
	err := rc.Close()
	if err != nil {
		log.Error(err)
	}
}
