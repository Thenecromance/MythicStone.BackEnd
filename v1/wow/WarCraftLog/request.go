package WarCraftLog

import (
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/ratedClient"
	"io"
	"net/http"
)

func request(req *http.Request) []byte {

	if accessToken == "" {
		auth()
	}

	req.Header.Add("Authorization", "Bearer "+accessToken)

	resp, err := ratedClient.Do(req, ratedClient.WarCraftLog)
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
