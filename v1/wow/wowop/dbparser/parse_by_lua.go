package dbparser

import (
	"MythicStone/v1/utils/log"
	"MythicStone/v1/wow/wowop/dbparser/enumerator"
	lua "github.com/yuin/gopher-lua"
	"os"
	"sync"
	"time"
)

type ParseByLua struct {
	lock  sync.Mutex
	cache []interface{}
}

func (p *ParseByLua) ParseDBString(content string) ([]interface{}, error) {
	tables := splitTables(content)
	//tableCnt := len(tables) // for multi tables run in different goroutines
	var wg sync.WaitGroup
	for _, table := range tables {
		go func() {
			wg.Add(1)
			defer wg.Done()
			p.parseTable(table)
		}()
	}
	wg.Wait()
	return p.cache, nil
}

func (p *ParseByLua) ParseDBFile(filePath string) ([]interface{}, error) {
	if _, ok := os.Stat(filePath); ok == nil {
		return nil, nil
	}

	buf, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	return p.ParseDBString(string(buf))
}

// parse a lua table which is thread safe and can be run in different goroutines
func (p *ParseByLua) parseTable(table string) {
	start := time.Now()
	defer log.Debugf("parsed %d records %s", len(p.cache), time.Since(start))
	// create a new lua state
	l := lua.NewState()
	defer l.Close()

	if err := l.DoString(table); err != nil {
		return
	}

	enum := enumerator.Enumerator{}
	if tbl, ok := l.GetGlobal("WOWOP_DATABASE_CN").(*lua.LTable); ok {
		tbl.ForEach(enum.Enumerate)
	}

	p.lock.Lock()
	defer p.lock.Unlock()
	p.cache = append(p.cache, enum.GetResult()...)
}

func NewParserByLua() *ParseByLua {
	return &ParseByLua{}
}
