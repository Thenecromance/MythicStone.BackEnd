package utils

import (
	"MythicStone/v1/utils/log"
	"io"
)

func CloseReader(rc io.ReadCloser) {
	err := rc.Close()
	if err != nil {
		log.Error(err)
	}
}
