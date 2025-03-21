package wowCN

import (
	"io"
	"net/http"
)

func request(req *http.Request) []byte {
	cli := &http.Client{}

	resp, err := cli.Do(req)
	if err != nil {
		return nil
	}

	defer resp.Body.Close()
	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}
	return buf

}
