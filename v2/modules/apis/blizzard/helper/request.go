package helper

import (
	"MythicStone/v2/Interface"
	"io"
	"net/http"
)

func Request(cli Interface.IHttpClient, req *http.Request) ([]byte, error) {
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return buf, err
}
