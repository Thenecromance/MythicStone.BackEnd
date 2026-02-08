package mysqlModule

import "gorm.io/gorm"

type BatchWriter struct {
	db        *gorm.DB
	batchSize int
	queue     chan any
}

func (w *BatchWriter) Start() {
	go func() {
		var batch []any
		for item := range w.queue {
			batch = append(batch, item)
			if len(batch) >= w.batchSize {
				w.flush(batch)
				batch = batch[:0] // Reset the batch slice
			}
		}

		if len(batch) > 0 {
			w.flush(batch)
		}
	}()
}

func (w *BatchWriter) flush(items []interface{}) error {
	return w.db.Transaction(func(tx *gorm.DB) error {
		return tx.CreateInBatches(items, w.batchSize).Error
	})
}
