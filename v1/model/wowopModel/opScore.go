package wowopModel

type SpecScore struct {
	Score    int
	RunTimes int
	Brackets map[int]int
	Details  map[int]int
}

func NewSpecScore() *SpecScore {
	return &SpecScore{
		Brackets: make(map[int]int),
		Details:  make(map[int]int),
	}
}

type PlayerScoreSummary struct {
	PlayerName string
	RealmName  string
	Overall    int
	SpecScores map[int]*SpecScore
}

func NewPlayerScoreSummary() *PlayerScoreSummary {
	return &PlayerScoreSummary{
		SpecScores: make(map[int]*SpecScore),
	}
}

type ServerData struct {
	// map[playerName]PlayerScoreSummary
	Players map[string]*PlayerScoreSummary
}

func NewServerData() *ServerData {
	return &ServerData{
		Players: make(map[string]*PlayerScoreSummary),
	}
}

type DBData struct {
	Servers map[string]*ServerData
}

func NewDBData() *DBData {
	return &DBData{
		Servers: make(map[string]*ServerData),
	}
}
