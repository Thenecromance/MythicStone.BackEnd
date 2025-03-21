package wowAPI

import (
	"MythicStone/wow/wowAPI/token"
	"io"
	"net/http"
)

func requestWithToken(req *http.Request) []byte {
	req.Header.Add("Authorization", "Bearer "+token.GetToken())

	client := &http.Client{}

	resp, err := client.Do(req)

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
