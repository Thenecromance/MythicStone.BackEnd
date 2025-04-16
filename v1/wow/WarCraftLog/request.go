package WarCraftLog

import (
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/ratedClient"
	"io"
	"net/http"
	"time"
)

func request(req *http.Request) ([]byte, int) {
	if accessToken == "" {
		auth()
	}

	req.Header.Add("Authorization", "Bearer "+accessToken)

	for {
		resp, err := ratedClient.Do(req, ratedClient.WarCraftLog)
		if err != nil {
			log.Error("Failed to request data from WarCraftLog, err: ", err)
			return nil, 404
		}

		defer resp.Body.Close()

		if resp.StatusCode == 200 {
			buf, err := io.ReadAll(resp.Body)
			if err != nil {
				log.Error("Failed to read response body, err: ", err)
				return nil, resp.StatusCode
			}
			return buf, resp.StatusCode
		}

		log.Warnf("Request failed with status code %d. Retrying...", resp.StatusCode)
		time.Sleep(10 * time.Second) // Wait before retrying
	}
}
