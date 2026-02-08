package model

type SystemStatus struct {
	*Memory
	*Cpu
	*LoadAvg

	TimeStamp int64
}

type Memory struct {
	Total, Used, Cached, Free, Active, Inactive, SwapTotal, SwapUsed, SwapFree uint64
}
type Cpu struct {
	User, System, Idle, Nice, Total uint64
}

type LoadAvg struct {
	Loadavg1, Loadavg5, Loadavg15 float64
}
