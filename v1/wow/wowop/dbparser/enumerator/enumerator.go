package enumerator

import (
	"MythicStone/v1/model/wowopModel"
	lua "github.com/yuin/gopher-lua"
)

type Enumerator struct {
	state
	servercache []interface{}
}

type state struct {
	server string
	player *wowopModel.PlayerScoreSummary
	specID int
	key    string
}

func (e *Enumerator) parseSingleSpecId(key, value lua.LValue) {
	//log.Infof("key:%v, value:%v", key, value)
	if e.key == "d" {
		e.player.SpecScores[e.specID].Details[int(key.(lua.LNumber))] = int(value.(lua.LNumber))
	} else {
		e.player.SpecScores[e.specID].Brackets[int(key.(lua.LNumber))] = int(value.(lua.LNumber))
	}
}

func (e *Enumerator) parseSpecs(specId, specScore lua.LValue) {
	//log.Infof("specId:%v, specScore:%v", specId, specScore)
	if _, ok := e.player.SpecScores[e.specID]; !ok {
		e.player.SpecScores[e.specID] = wowopModel.NewSpecScore()
	}
	switch specId.String() {
	case "s":
		e.player.SpecScores[e.specID].Score = int(specScore.(lua.LNumber))
	case "r":
		e.player.SpecScores[e.specID].RunTimes = int(specScore.(lua.LNumber))
	case "b", "d":
		e.key = specId.String()
		if tbl, ok := specScore.(*lua.LTable); ok {
			tbl.ForEach(e.parseSingleSpecId)
		}
	}

}

func (e *Enumerator) parseSummary(key, value lua.LValue) {
	if key.String() == "o" {
		e.player.Overall = int(value.(lua.LNumber))
	} else /*if key.String() == "specScores"*/ {
		e.specID = int(key.(lua.LNumber))
		if tbl, ok := value.(*lua.LTable); ok {
			tbl.ForEach(e.parseSpecs)
		}
	}
}

func (e *Enumerator) Enumerate(server, players lua.LValue) {
	e.server = server.String()
	if tbl, ok := players.(*lua.LTable); ok {
		tbl.ForEach(e.iteratePlayer)
	}

}

func (e *Enumerator) iteratePlayer(player, playerData lua.LValue) {
	e.player = wowopModel.NewPlayerScoreSummary()
	e.player.RealmName = e.server
	playerName := player.String()
	e.player.PlayerName = playerName

	if tbl, ok := playerData.(*lua.LTable); ok {
		tbl.ForEach(e.parseSummary)
	}

	e.servercache = append(e.servercache, e.player)
}

func (e *Enumerator) GetResult() []interface{} {
	return e.servercache
}
