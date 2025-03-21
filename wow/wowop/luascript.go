package wowop

import (
	"github.com/yuin/gluamapper"
	lua "github.com/yuin/gopher-lua"
)

type RoleName string
type SpecID int

type CompactData struct {
	SpecScore int         // need to divided by 10 // origin is "s"
	RunCounts int         // origin is "r"
	Brackets  map[int]int // origin is "b"
	Details   map[int]int // origin is "d"
}
type PlayerData struct {
	CompactScore int // need to divided by 10 // origin is "o"
	SpecData     map[SpecID]CompactData
}
type LuaDB struct {
	RealmName string
	RealmData map[RoleName]PlayerData
}

type Spec struct {
	Score        float32
	RunCount     int
	Brackets     map[string]float32
	ScoreDetails map[string]float32
}
type Expand struct {
	Specs     map[string]Spec
	Score     float32
	TotalRuns int
}

func (w *WowOp) CalculatePlayerScore(data *lua.LTable) {
	// calculate the playerService score
	// get the data from the storage
	// calculate the score
	// store the score to the storage

	l := w.calculator
	if err := w.calculator.CallByParam(lua.P{
		Fn:      l.GetGlobal("ExpandPlayerData"),
		NRet:    1,
		Protect: true,
	}, data); err != nil {
		panic(err)
	}
	ret := l.Get(-1)
	l.Pop(1)

	res := Expand{}
	if err := gluamapper.Map(ret.(*lua.LTable), &res); err != nil {
		panic(err)
	}
	//log.Debug("map parser executed in ", time.Since(start))

}
