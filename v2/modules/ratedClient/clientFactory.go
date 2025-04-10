package ratedClientModule

import (
	"context"
	"net/http"
	"sync"
)

type safeClient struct {
	_lock sync.Mutex
	_cli  *http.Client
}

func (sc *safeClient) doRequest(request *http.Request) (*http.Response, error) {
	sc._lock.Lock()
	defer sc._lock.Unlock()
	return sc._cli.Do(request)
}

func initClient() *safeClient {
	return &safeClient{
		_cli: &http.Client{},
	}
}

type clientPool struct {
	clients  []*safeClient
	head     int
	tail     int
	count    int
	capacity int

	mtx      sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
}

func (p *clientPool) doRequest(request *http.Request) (*http.Response, error) {
	client := p.get()
	defer p.put(client)

	return client.doRequest(request)
}

func (p *clientPool) get() *safeClient {
	p.mtx.Lock()
	defer p.mtx.Unlock()

	for p.count == 0 {
		p.notEmpty.Wait()
	}

	client := p.clients[p.head]
	p.head = (p.head + 1) % p.capacity
	p.count--

	p.notFull.Signal()

	return client
}

func (p *clientPool) put(client *safeClient) {
	p.mtx.Lock()
	defer p.mtx.Unlock()

	for p.count == p.capacity {
		p.notFull.Wait()
	}

	p.clients[p.tail] = client
	p.tail = (p.tail + 1) % p.capacity
	p.count++

	p.notEmpty.Signal()
}
func (p *clientPool) close() {
	p.mtx.Lock()
	defer p.mtx.Unlock()

	for i := 0; i < p.count; i++ {
		client := p.clients[(p.head+i)%p.capacity]
		client._cli.CloseIdleConnections()
	}

	p.count = 0
	p.head = 0
	p.tail = 0

	p.notEmpty.Broadcast()
	p.notFull.Broadcast()
}

func initPool(capacity int) *clientPool {
	p := &clientPool{
		clients:  make([]*safeClient, capacity),
		capacity: capacity,
	}
	for idx := range capacity {
		p.clients[idx] = initClient()
	}
	p.notEmpty = sync.NewCond(&p.mtx)
	p.notFull = sync.NewCond(&p.mtx)

	return p
}

type clientFactory struct {
	pools []*clientPool
}

func (cf *clientFactory) Do(cliType int, request *http.Request) (*http.Response, error) {
	if cliType < 0 || cliType >= len(cf.pools) {
		return nil, http.ErrNotSupported
	}

	getLimiter(cliType).Wait(context.Background())

	pool := cf.pools[cliType]
	return pool.doRequest(request)
}

func (cf *clientFactory) close() {
	for _, pool := range cf.pools {
		pool.close()
	}
}

func initFactory(capacity int) *clientFactory {

	cf := &clientFactory{
		pools: make([]*clientPool, Count),
	}
	for i := range Count {
		cf.pools[i] = initPool(capacity)
	}

	return cf
}
