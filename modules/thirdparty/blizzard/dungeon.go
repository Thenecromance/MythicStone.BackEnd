package blizzardModule

import (
	"context"
	"fmt"
)

type MythicDungeon struct {
	Affix
	Period
	Season
}

func (MythicDungeon) Index(ctx context.Context) []byte {
	path := "mythic-keystone/dungeon/index"
	nspc := "dynamic"
	return requestHandler(ctx, path, nspc)
}

func (MythicDungeon) Dungeon(ctx context.Context, id int) []byte {
	path := fmt.Sprintf("mythic-keystone/dungeon/%d", id)
	nspc := "dynamic"
	return requestHandler(ctx, path, nspc)
}

type Affix struct {
}

func (Affix) Index(ctx context.Context) []byte {
	path := "keystone-affix/affix/index"
	nspc := "static"
	return requestHandler(ctx, path, nspc)
}

func (Affix) Affix(ctx context.Context, id int) []byte {
	path := fmt.Sprintf("keystone-affix/%d", id)
	nspc := "static"
	return requestHandler(ctx, path, nspc)
}

type Period struct{}

func (Period) Index(ctx context.Context) []byte {
	path := "mythic-keystone/period/index"
	nspc := "dynamic"
	return requestHandler(ctx, path, nspc)
}
func (Period) Period(ctx context.Context, id int) []byte {
	path := fmt.Sprintf("mythic-keystone/period/%d", id)
	nspc := "dynamic"
	return requestHandler(ctx, path, nspc)
}

type Season struct{}

func (Season) Index(ctx context.Context) []byte {
	path := "mythic-keystone/season/index"
	nspc := "dynamic"
	return requestHandler(ctx, path, nspc)
}

func (Season) Season(ctx context.Context, id int) []byte {
	path := fmt.Sprintf("mythic-keystone/season/%d", id)
	nspc := "dynamic"
	return requestHandler(ctx, path, nspc)
}
