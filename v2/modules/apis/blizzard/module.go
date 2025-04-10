// Auto-generated file
package blizzardModule

import (
	"MythicStone/v2/Interface" // interface support do not edit
	"MythicStone/v2/global"
	"MythicStone/v2/initialize" // auto register support
	"MythicStone/v2/modules/apis/blizzard/auth"
	"MythicStone/v2/modules/apis/blizzard/class"
	"MythicStone/v2/modules/apis/blizzard/helper"
	mythicstoneinfo "MythicStone/v2/modules/apis/blizzard/mythicStoneInfo"
	"MythicStone/v2/modules/apis/blizzard/race"
	"MythicStone/v2/modules/apis/blizzard/specialization"
	"sync"
	"sync/atomic"
	"time"
)

func init() {
	//auto register module to the system
	initialize.ModuleList = append(initialize.ModuleList, New())
}

type Module struct {
	meta Interface.MetaData // all module's meta data will be stored here
	// add your module specific fields here

	// http client for request game data from blizzard's api this client is managed by other module
	client Interface.IHttpClient

	// authorization token
	token string
	// authorization token expire time, which is controlled by blizzard server
	time_expire int64
	// quit signal for the module
	quit atomic.Bool
	// when update blizzard auth token, need to block all of the request from other module
	waitToken sync.RWMutex

	// all sub api category,
	classApi          class.ClassApi
	mythicApi         mythicstoneinfo.MythicStoneInfo
	raceApi           race.RaceApi
	specializationApi specialization.SpecializationApi
}

// requestDependencies will request all of the dependencies for this module
// do not edit this function
func (m *Module) requestDependencies() {
	// add your module specific dependencies here

	// if the RequestedModule is nil, then don't need to do anything
	if m.meta.RequestedModule == nil {
		return
	}

	// initialize the dependices map
	m.meta.Denpendices = make(map[string]Interface.IModule)

	for _, moduleName := range m.meta.RequestedModule {
		ptr := global.GetModule(moduleName) // request the module from the engine then store all of the ptr in the map
		if ptr == nil {
			continue
		}
		m.meta.Denpendices[moduleName] = ptr
	}

}

// Initialize implements Interface.IModule.
func (m *Module) Initialize() error {
	m.requestDependencies()

	loadConfig()

	// to reduce the initialize time, just let the first time token request run in a new thread (need to locked)
	// if not locked, m.Run() will also raise a panic(just because of the token_expire time is not set)
	go func() {
		m.waitToken.Lock()
		defer m.waitToken.Unlock()

		m.token, m.time_expire = auth.Authorization()
		_ = helper.SetUpAuthedToken(m.token)
	}()

	return nil
}

// ShutDown implements Interface.IModule.
func (m *Module) ShutDown() error {
	m.quit.Store(false)
	m.client = nil // release the client(it's life cycle is managed by other module)
	m.token = ""

	return nil
}

// Meta implements Interface.IModule.
func (m *Module) Meta() Interface.MetaData {
	return m.meta
}

// Name implements Interface.IModule.
func (m *Module) Name() string {
	return m.meta.Name
}

// Run implements Interface.IModule.
func (m *Module) Run() error {
	// if module need to run in a single thread(goroutine)
	// put it here

	for m.quit.Load() {
		//when update authorization token use write lock
		m.waitToken.Lock()
		defer m.waitToken.Unlock()

		<-time.NewTimer(time.Duration(m.time_expire-10*60 /*10 min*/) * time.Second).C
		m.token, m.time_expire = auth.Authorization()
		if err := helper.SetUpAuthedToken(m.token); err != nil {
			return err
		}
	}

	return nil
}

func New() Interface.IModule {
	return &Module{
		meta: Interface.MetaData{
			Name:            "module.blizzard",
			Desc:            "offcial Wow API supported from blizzard",
			RequestedModule: nil, // add your module dependencies here don't need to add "module." prefix
			// for example: []string{"ratedClient", "grom"}
		},
	}
}

// ---------------------------------------------------------------------------------//
// api provider

func (m *Module) Class() class.ClassApi {
	return m.classApi
}

func (m *Module) MythicStoneInfo() mythicstoneinfo.MythicStoneInfo {
	return m.mythicApi
}

func (m *Module) Race() race.RaceApi {
	return m.raceApi
}

func (m *Module) Specialization() specialization.SpecializationApi {
	return m.specializationApi
}
