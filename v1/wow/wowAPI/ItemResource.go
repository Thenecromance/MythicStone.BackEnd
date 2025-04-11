package wowAPI

import (
	"encoding/json"
	"fmt"
)

func RequestItemByID(id int) string {
	buf := api(fmt.Sprintf("/data/wow/media/item/%d", id))
	var response struct {
		Assets []struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		} `json:"assets"`
	}
	json.Unmarshal(buf, &response)

	if len(response.Assets) > 0 {
		return response.Assets[0].Value
	}
	return ""
}

//229292,219331
