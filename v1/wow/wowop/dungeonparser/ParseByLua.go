package dungeonparser

import (
	"MythicStone/v1/model/wowopModel"
	"MythicStone/v1/utils/file"
	"MythicStone/v1/utils/log"
	"encoding/json"
	"github.com/yuin/gluamapper"
	lua "github.com/yuin/gopher-lua"
	"os"
)

/*
parse the dungeonService spec performance data from the lua script section
*/

type LuaParser struct {
	DbParserBase

	script *lua.LState

	cache []interface{}

	ZoneIDMap map[int]int
}

func (p *LuaParser) ParseDBString(content string) ([]interface{}, error) {

	buf, err := file.Read("Resource/ZoneIDMap.json")
	if err != nil {
		return nil, err
	}

	json.Unmarshal(buf, &p.ZoneIDMap)

	p.parsePerformance(content)

	return p.cache, nil
}

func (p *LuaParser) ParseDBFile(filePath string) ([]interface{}, error) {
	buf, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	p.parsePerformance(string(buf))

	return p.cache, nil
}

func (p *LuaParser) parsePerformance(content string) {
	/*if err := w.specData.DoString(string(w.DungeonSpecPerformance)); err != nil {
		log.Error(err)
		return
	}*/
	if err := p.script.DoString(content); err != nil {
		log.Error(err)
		return
	}

	db := p.script.GetGlobal("WOWOP_SPEC_PERFORMANCE")
	if db == nil {
		log.Error("WOWOP_SPEC_PERFORMANCE is nil")
		return
	}

	//var data map[int]DungeonPerformance
	p.parserDungeonSpecPerformance(db.(*lua.LTable))

	/*stamp := utils.TimeToStamp(p.ModInfo.FileDate)
	for i := range p.cache {
		p.cache[i].TimeStamp = stamp
	}*/

}

func (p *LuaParser) parserDungeonSpecPerformance(db *lua.LTable) {
	// just parse the data from the lua script
	//var perf wowopModel.DungeonSpecPerformance
	db.ForEach(func(k, v lua.LValue) {
		p.parseSpecs(p.ZoneIDMap[int(k.(lua.LNumber))], v.(*lua.LTable))

	})
}

func (p *LuaParser) parseSpecs(dungoneID int, tbl *lua.LTable) {

	tbl.ForEach(func(k, v lua.LValue) {
		if v.Type() == lua.LTTable {
			//log.Debugf("%s[%s]", k.String(), v.Type().String())
			v.(*lua.LTable).ForEach(func(k, v lua.LValue) {
				if v.Type() == lua.LTTable {
					p.parseSpecInLevel(dungoneID, int(k.(lua.LNumber)), v.(*lua.LTable))
				}
			})
		}
	})
}

func (p *LuaParser) parseSpecInLevel(dungeonID, specID int, tbl *lua.LTable) {
	// parse level
	tbl.ForEach(func(k, v lua.LValue) {
		if v.Type() == lua.LTTable {
			//log.Debugf("%d %d %s?", dungeonID, specID, k.String())

			v.(*lua.LTable).ForEach(func(k, v lua.LValue) {
				if v.Type() == lua.LTTable {
					p.parserLevelDetails(dungeonID, specID, int(k.(lua.LNumber)), v.(*lua.LTable))
				}
			})
		}
	})
}

func (p *LuaParser) parserLevelDetails(dungeonID, specID, level int, tbl *lua.LTable) {

	perf := &wowopModel.DungeonSpecPerformance{
		DungeonID: dungeonID,
		SpecID:    specID,
		KeyLevel:  level,
	}

	// just directly use map to parse the data
	if err := gluamapper.Map(tbl, &perf); err != nil {
		panic(err)
	}

	p.cache = append(p.cache, perf)

}

func NewParserByLua() *LuaParser {
	return &LuaParser{
		script: lua.NewState(),
		cache:  make([]interface{}, 0),
	}
}
