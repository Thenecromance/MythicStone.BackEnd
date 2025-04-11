package wowopModel

type DungeonSpecPerformance struct {
	DungeonID int `gorm:"primaryKey"`
	SpecID    int `gorm:"primaryKey"`
	KeyLevel  int `gorm:"primaryKey"`
	//TimeStamp int64

	TotalRuns              int
	AvgDeathsPerHour       float32
	AvgInterruptsPerMinute float32
	AvgHeavyFails          float32
	AvgDps                 int
	AvgHps                 int
	AvgDeaths              float32
	AvgInterrupts          float32
}
