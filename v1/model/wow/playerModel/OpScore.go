package playerModel

/*
Do not store in the database, only used in the service layer
*/

type OpScore struct {
	Score     float32
	TotalRuns int
	SpecScore map[int]float32
	Brackets  map[int]map[int]float32
}
