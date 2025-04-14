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
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

func init() {
	// Automatically registers the module to the system during initialization.
	initialize.ModuleList = append(initialize.ModuleList, New())
}

type Module struct {
	meta           Interface.MetaData
	quit           atomic.Bool
	waitAuthToken  sync.RWMutex
	requestHandler func(*http.Request) (*http.Response, error)
	logger         Interface.ILogger
	apis           map[string]interface{}

	token      string
	timeExpire int64
}

// requestDependencies will request all of the dependencies for this module.
// It ensures that all required modules are available and stores their references.
func (m *Module) requestDependencies() {
	// add your module specific dependencies here

	// if the RequestedModule is nil, then don't need to do anything
	if m.meta.RequestedModule == nil {
		return
	}

	// initialize the dependencies map
	m.meta.Dependencies = make(map[string]Interface.IModule)

	for _, moduleName := range m.meta.RequestedModule {
		ptr := global.GetModule(moduleName) // request the module from the engine then store all of the ptr in the map
		if ptr == nil {
			continue
		}
		m.meta.Dependencies[moduleName] = ptr
	}

}

// Initialize implements Interface.IModule.
// It initializes the module by setting up dependencies, loading configuration,
// and starting the process to fetch the authorization token.
func (m *Module) Initialize() error {
	m.requestDependencies()

	loadConfig()

	// to reduce the initialize time, just let the first time token request run in a new thread (need to locked)
	// if not locked, m.Run() will also raise a panic (just because of the token_expire time is not set)
	go func() {
		m.waitAuthToken.Lock()
		defer m.waitAuthToken.Unlock()

		m.token, m.timeExpire = auth.Authorization()
		_ = helper.SetUpAuthedToken(m.token)
	}()

	m.apis = map[string]interface{}{
		"playable-class":          &class.ClassApi{},
		"playable-specialization": &specialization.SpecializationApi{},
		"playable-race":           &race.RaceApi{},
		"mythic-keystone":         &mythicstoneinfo.MythicKeystoneDungeon{},
	}

	for name, api := range m.apis {
		if initializer, ok := api.(interface {
			Init(func(*http.Request) string, Interface.ILogger, string)
		}); ok {
			initializer.Init(m.makeRequest, m.logger, name)
		}
	}

	return nil
}

// ShutDown implements Interface.IModule.
// It gracefully shuts down the module by resetting the token and stopping its operations.
func (m *Module) ShutDown() error {
	m.quit.Store(true)
	m.token = ""

	return nil
}

// Meta implements Interface.IModule.
// It returns the metadata of the module, including its name, description, and dependencies.
func (m *Module) Meta() Interface.MetaData {
	return m.meta
}

// Name implements Interface.IModule.
// It returns the name of the module.
func (m *Module) Name() string {
	return m.meta.Name
}

// Run implements Interface.IModule.
// It runs the module in a loop, periodically refreshing the authorization token.
func (m *Module) Run() error {
	// if module need to run in a single thread(goroutine)
	// put it here

	for m.quit.Load() {
		//when update authorization token use write lock
		m.waitAuthToken.Lock()
		m.token, m.timeExpire = auth.Authorization()
		if err := helper.SetUpAuthedToken(m.token); err != nil {
			m.waitAuthToken.Unlock()
			return err
		}
		m.waitAuthToken.Unlock()

		<-time.NewTimer(time.Duration(m.timeExpire-10*60 /*10 min*/) * time.Second).C
	}

	return nil
}

// New creates a new instance of the Module with its metadata initialized.
func New() Interface.IModule {
	return &Module{
		meta: Interface.MetaData{
			Name:            "module.blizzard",
			Desc:            "offcial Wow API supported from blizzard",
			RequestedModule: []string{"module.ratedClient"}, // add your module dependencies here don't need to add "module." prefix
			// for example: []string{"ratedClient", "grom"}
		},
	}
}

// ---------------------------------------------------------------------------------//
// api provider

// GetApi provides access to the API by name.
func (m *Module) GetApi(name string) interface{} {
	return m.apis[name]
}

// makeRequest sends an HTTP request using the provided request handler.
// It ensures thread safety during token updates and handles the response.
func (m *Module) makeRequest(req *http.Request) string {
	m.waitAuthToken.RLock()
	defer m.waitAuthToken.RUnlock()

	resp, err := m.requestHandler(req)
	if err != nil {
		m.logger.Error("request specialization error", err)
		return ""
	}

	if resp == nil {
		m.logger.Error("request specialization error", "response is nil")
		return ""
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		m.logger.Errorf("fail to get specialization, status code: %d", resp.StatusCode)
		return ""
	}
	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		m.logger.Error("read response body error", err)
		return ""
	}
	return string(buf)
}
