package curseforge

import (
	"MythicStone/v1/global"
	"MythicStone/v1/utils"
	"MythicStone/v1/utils/log"
	"encoding/json"
	"io"
	"net/http"
)

type ModInfo struct {
	DownloadUrl     string `json:"downloadUrl"`
	FileFingerprint int    `json:"fileFingerprint"`
	FileLength      int    `json:"fileLength"`
	FileSizeOnDisk  int    `json:"fileSizeOnDisk"`
	FileDate        string `json:"fileDate"`
}

type CurseForge struct {
	cli http.Client
}

func NewCurseForge() *CurseForge {
	c := &CurseForge{
		cli: http.Client{},
	}
	if c.internalCheck() {
		return c
	}

	log.Error("CurseForge token is not set")
	return nil
}

func (cf *CurseForge) internalCheck() bool {
	return global.Setting.CurseForgeToken != ""
}

func (cf *CurseForge) ModInfo(modID string) ModInfo {
	url := "https://api.curseforge.com/v1/mods/" + modID
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("x-api-key", global.Setting.CurseForgeToken)

	resp, err := cf.cli.Do(req)
	if err != nil {
		return ModInfo{}
	}

	defer utils.CloseReader(resp.Body)

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(err)
		return ModInfo{}
	}
	//
	//log.Debug(string(buf))

	var respObj struct {
		Data struct {
			LatestFiles []ModInfo `json:"latestFiles"`
		} `json:"data"`
	}

	if err := json.Unmarshal(buf, &respObj); err != nil {
		log.Error(err)
		return ModInfo{}
	}

	if len(respObj.Data.LatestFiles) == 0 {
		return ModInfo{}
	}

	return respObj.Data.LatestFiles[0]

}

func (cf *CurseForge) DownloadFile(url string) ([]byte, error) {

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("x-api-key", global.Setting.CurseForgeToken)

	resp, err := cf.cli.Do(req)
	if err != nil {
		return nil, err
	}

	defer utils.CloseReader(resp.Body)

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error(err)
		return nil, err
	}
	return data, nil

}
