package wowCN

import (
	"MythicStone/utils/log"
	"MythicStone/wow/ratedClient"
	"io"
	"net/http"
)

func request(req *http.Request) []byte {
	resp, err := ratedClient.Do(req, ratedClient.NetEase)
	if err != nil {
		log.Error("fail to request data from netEase, err: ", err)
		return nil
	}

	defer resp.Body.Close()

	if buf, err := io.ReadAll(resp.Body); err != nil {
		log.Error("fail to request data from netEase, err: ", err)
		return nil
	} else {
		return buf
	}
}
