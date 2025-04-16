package blizzardModule

import "fmt"

type MythicDungeon struct {
	Affix
	Period
	Season
}

func (MythicDungeon) Index() []byte {
	path := "mythic-keystone/dungeon/index"
	nspc := "dynamic"
	return requestHandler(path, nspc)
}

func (MythicDungeon) Dungeon(id int) []byte {
	path := "mythic-keystone/dungeon/%d"
	nspc := "dynamic"
	return requestHandler(path, nspc)
}

type Affix struct {
}

func (Affix) Index() []byte {
	path := "keystone-affix/affix/index"
	nspc := "static"
	return requestHandler(path, nspc)
}

func (Affix) Affix(id int) []byte {
	path := "keystone-affix/%d"
	nspc := "static"
	return requestHandler(path, nspc)
}

type Period struct{}

func (Period) Index() []byte {
	path := "mythic-keystone/period/index"
	nspc := "dynamic"
	return requestHandler(path, nspc)
}
func (Period) Period(id int) []byte {
	path := fmt.Sprintf("mythic-keystone/period/%d", id)
	nspc := "dynamic"
	return requestHandler(path, nspc)
}

type Season struct{}

func (Season) Index() []byte {
	path := "mythic-keystone/season/index"
	nspc := "dynamic"
	return requestHandler(path, nspc)
}

func (Season) Season(id int) []byte {
	path := fmt.Sprintf("mythic-keystone/season/%d", id)
	nspc := "dynamic"
	return requestHandler(path, nspc)
}
