package class

import (
	"MythicStone/v2/modules/apis/blizzard/helper"
	"strconv"
	"sync"
)

var path = "playable-class"

type ClassApi struct {
	rwLock *sync.RWMutex
}

// ClassesIndex  Returns an index of playable classes.
func (p *ClassApi) ClassesIndex() {
	p.rwLock.RLock()
	defer p.rwLock.RUnlock()

	const sub = "index"
	req := helper.NewReqeust("GET", path, sub, "static")

}

// Class Returns a playable class by ID.
func (p *ClassApi) Class(classId int) {
	p.rwLock.RLock()
	defer p.rwLock.RUnlock()
	sub := "/" + strconv.FormatInt(int64(classId), 10)
	req := helper.NewReqeust("GET", path, sub, "static")
}

// ClassMedia Returns a playable class media by ID.
func (p *ClassApi) ClassMedia(classId int) {
	p.rwLock.RLock()
	defer p.rwLock.RUnlock()

	// todo: this path is not correct
	sub := "/" + strconv.FormatInt(int64(classId), 10) + "/media"
	req := helper.NewReqeust("GET", path, sub, "static")
}
