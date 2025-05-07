package batcher

import (
	"MythicStone/v1/global"
	"MythicStone/v1/utils/log"
	"reflect"
	"sync"
	"time"
)

type Inserter struct {
	batchSize    int              // max size of the batch
	batchTimeout time.Duration    // time out to flush the data
	inputChan    chan interface{} // receive data from outside
	mu           sync.Mutex       // protect buffer
	buffer       []interface{}    // all passed in data will be stored here
	flushChan    chan struct{}    // notify the goroutine to flush the data

	modelType reflect.Type // holding the original type of the data

	batchesProcessCallback func(interface{}) // the way to process the batch data

	retriedTimes int
}

func NewInserter(batchSize int, timeout time.Duration) *Inserter {

	ins := &Inserter{
		batchSize:    batchSize,
		batchTimeout: timeout,
		inputChan:    make(chan interface{}, 1000),
		flushChan:    make(chan struct{}, 1),
		buffer:       make([]interface{}, 0),
		retriedTimes: 3,
		/*modelType:    reflect.TypeOf(&wowopModel.TestData{}),*/ // don't need to set the models type here , it will be set when the first data come in
	}

	go ins.run()
	return ins
}

func (i *Inserter) SetBatchesProcessCallback(callback func(interface{})) {
	i.batchesProcessCallback = callback
}

func (i *Inserter) defaultBatchesProcessCallback(data interface{}) {

	/*	if result := global.DB.CreateInBatches(data, 1000); result.Error != nil {
			log.Error(result.Error)
		} else {
			log.Debug(result.RowsAffected)
		}*/

	// already set the batch size in the storage connection
	if result := global.DB.Create(data); result.Error != nil {
		log.Error(result.Error)
	} else {
		log.Debug(result.RowsAffected)
	}

}

func (i *Inserter) Insert(data interface{}) {
	if i.modelType == nil {
		i.modelType = reflect.TypeOf(data)
	}
	i.inputChan <- data
}

func (i *Inserter) InsertDatas(datas []interface{}) {
	for _, data := range datas {
		i.Insert(data)
	}
}

func (i *Inserter) run() {
	ticker := time.NewTicker(i.batchTimeout)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if i.retriedTimes > 3 {
				return
			}
			i.flush()
		case <-i.flushChan:
			i.flush()
		case data := <-i.inputChan:
			i.mu.Lock()
			i.retriedTimes = 0
			i.buffer = append(i.buffer, data)
			if len(i.buffer) >= i.batchSize {
				i.flush()
			}
			i.mu.Unlock()
		}
	}
}

func (i *Inserter) flush() {
	if len(i.buffer) == 0 {
		i.retriedTimes++
		log.Debug("buffer is empty no need to flush")
		return
	}
	log.Debug("start to convert data")

	sliceValue := reflect.MakeSlice(reflect.SliceOf(i.modelType), 0, len(i.buffer))
	// 复制数据到临时变量，快速释放锁
	for _, item := range i.buffer {
		// 检查item类型是否匹配modelType
		if reflect.TypeOf(item) != i.modelType {
			log.Error("Type mismatch in buffer")
			continue
		}
		sliceValue = reflect.Append(sliceValue, reflect.ValueOf(item))
	}

	log.Debug("reset buffer")
	i.buffer = make([]interface{}, 0)

	dataSlice := sliceValue.Interface()

	log.Debug("start to insert data to storage")

	i.batchesProcessCallback(dataSlice)

}
