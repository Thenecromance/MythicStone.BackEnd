package wowAPI

import (
	"MythicStone/v1/wow/ratedClient"
	"MythicStone/v1/wow/wowAPI/token"
	"io"
	"net/http"
)

func requestWithToken(req *http.Request) []byte {
	req.Header.Add("Authorization", "Bearer "+token.GetToken())

	resp, err := ratedClient.Do(req, ratedClient.NetEase)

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
