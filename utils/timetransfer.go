package utils

import "time"

func TimeToStamp(timeStr string) int64 {
	t, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		panic(err)
	}

	return t.Unix()
}

func StampToTime(stamp int64) string {
	return time.Unix(stamp, 0).String()
}

func IsTimeout(timestamp int64, isMillisecond bool, timeout time.Duration) bool {
	var givenTime time.Time
	if isMillisecond {
		givenTime = time.Unix(0, timestamp*int64(time.Millisecond)) // 毫秒转纳秒
	} else {
		givenTime = time.Unix(timestamp, 0) // 秒级
	}
	return time.Since(givenTime) > timeout
}
