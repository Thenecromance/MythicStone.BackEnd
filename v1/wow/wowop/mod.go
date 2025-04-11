package wowop

import (
	"MythicStone/v1/storage/locals/db"
	"MythicStone/v1/storage/locals/db/batcher"
	"MythicStone/v1/utils"
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/curseforge"
	"MythicStone/v1/wow/wowop/dbparser"
	"MythicStone/v1/wow/wowop/dungeonparser"
	"archive/zip"
	"bytes"
	lua "github.com/yuin/gopher-lua"
	"io"
	"strings"
	"time"
)

const (
	modID                  = "1152091"
	cndb                   = "database_CN.lua"
	dungeonSpecPerformance = "database_spec_performance.lua"
)

const (
	cndbIdx = iota
	dungeonSpecPerformanceIdx
)

type WowOp struct {
	info            curseforge.ModInfo     // all mod's info
	downloader      *curseforge.CurseForge // this downloader should be move to other place to avoid duplicate code
	lastFingerPrint int                    // record the last time the plugin has been updated
	// for test the lua script
	calculator *lua.LState

	// parse the data from the lua script
	// 2 of this interface is same lol, just because I still don't sure it will be same in the future or not
	specParser dungeonparser.IParser
	cnDbParser dbparser.IParser

	// Dungeon result cache but this should not be here
	specDbBatcher *batcher.Inserter
	readyToSend   bool
	cache         []interface{}
}

func (w *WowOp) init() bool {

	// preload the lua script
	/*	if err := w.calculator.DoFile("./calculate.lua"); err != nil {
		log.Error(err)
		return false
	}*/

	return true
}

// checkPluginVersion checks the plugin version
func (w *WowOp) checkPluginVersion() {
	w.info = w.downloader.ModInfo(modID)
}

func (w *WowOp) needToUpdate() bool {
	// lastFingerPrint is 0 means this object never update before
	// lastFingerPrint != FileFingerprint means the plugin need to be update
	return w.lastFingerPrint == 0 || w.lastFingerPrint != w.info.FileFingerprint
}

func (w *WowOp) unzipMod(zippedBuffer []byte) []*zip.File {
	reader := bytes.NewReader(zippedBuffer)

	//decompress the zip file
	zipReader, err := zip.NewReader(reader, int64(w.info.FileLength))
	if err != nil {
		log.Error(err)
		return nil
	}

	return zipReader.File

}

// downloadModFile downloads the plugin from the curseforge server
func (w *WowOp) downloadModFile() ([][]byte, error) {
	buf, err := w.downloader.DownloadFile(w.info.DownloadUrl)

	if err != nil {
		return nil, err
	}
	filesEntry := w.unzipMod(buf)

	result := make([][]byte, 2)

	// what I need just database_CN.lua and database_spec_performance.lua , so just read these two files
	// in this way just need to read zip file entry and get 2 files data, no more need to decompress all files
	for _, f := range filesEntry {
		if strings.Contains(f.Name, cndb) {
			result[cndbIdx] = w.read(f)
			continue
		}
		if strings.Contains(f.Name, dungeonSpecPerformance) {
			result[dungeonSpecPerformanceIdx] = w.read(f)
			continue
		}
	}
	return result, nil
}

func (w *WowOp) read(f *zip.File) []byte {
	rc, err := f.Open()
	if err != nil {
		log.Error(err)
		return nil
	}

	buf, err := io.ReadAll(rc)
	if err != nil {
		log.Error(err)
		return nil
	}

	defer utils.CloseReader(rc)

	return buf
}

// Update updates the plugin but so far it looks so dirty
// in addition, this method will be used in timer system to update the plugin data
func (w *WowOp) Update() {

	w.checkPluginVersion()
	if w.needToUpdate() {
		// update the plugin fingerprint to mark the plugin has been updated
		w.lastFingerPrint = w.info.FileFingerprint // or just you can consider this as a flag to mark the plugin has been updated

		// need to update
		if datas, err := w.downloadModFile(); err != nil {
			log.Error("fail to downloadModFile wowopModel.io from curseforge... with error: ", err)
			return
		} else {

			// parse the CN player's data from the lua script

			go func() {
				w.readyToSend = false
				start := time.Now()
				w.cache, err = w.cnDbParser.ParseDBString(string(datas[cndbIdx]))
				if err != nil {
					return
				}
				log.Debugf("parse CNDB cost: %s , get %d storage", time.Since(start), len(w.cache))
				w.readyToSend = true
			}()

			//parse the dungeon spec performance data
			//about using lua to directly to parse the data from the lua script's cost,
			//although it's not the best way to do this, but I think it's ok and I could afford it
			go func() {
				start := time.Now()

				// parse the data from the lua script
				data, err := w.specParser.ParseDBString(string(datas[dungeonSpecPerformanceIdx]))

				if err != nil {
					return
				}

				/*for _, v := range data {
					info := v.(*wowopModel.DungeonSpecPerformance)
					info.TimeStamp = utils.TimeToStamp(w.info.FileDate)
					w.DungeonCache = append(w.DungeonCache, info)
				}*/

				w.specDbBatcher.InsertDatas(data)
				log.Debug("parse dungeon spec performance cost:", time.Since(start))
			}()

		}
	}

}

func (w *WowOp) GetCNDB() []interface{} {
	//block until the data is ready
	for !w.readyToSend {
		time.Sleep(1 * time.Second)
	}
	return w.cache
}

/*
Both GetCNDB and GetDungeonSpecPerformance are lua script,but it only contains data, so I just use lua to parse the data.
But it seems like a bad idea to use lua to import the data,too waste time and memory....
*/

func New() *WowOp {
	w := &WowOp{
		readyToSend: false,
		downloader:  curseforge.NewCurseForge(),
		calculator:  lua.NewState(),

		specParser:    dungeonparser.NewParserByLua(),
		specDbBatcher: batcher.NewInserter(1000, 5*time.Second),

		cnDbParser: dbparser.NewParserByLua(),
	}

	w.specDbBatcher.SetBatchesProcessCallback(db.SaveDungeonSpecPerformance)

	if w.init() {
		return w
	}
	return nil
}
