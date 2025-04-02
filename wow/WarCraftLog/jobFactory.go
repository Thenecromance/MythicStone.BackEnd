package WarCraftLog

import "time"

type Job struct {
	ServerLimit    int
	ServerPage     int
	CharacterLimit int
	CharacterPage  int
}

type JobFactory struct {
	jobQueue   chan *Job
	handler    func(*Job) error
	outOfLimit bool
}

/*
	func (jf *JobFactory) GetJob() *Job {
		return <-jf.jobQueue
	}
*/

func (jf *JobFactory) SetHandler(handler func(*Job) error) {
	jf.handler = handler
}

func (jf *JobFactory) PutJob(job *Job) {
	jf.jobQueue <- job
}

func (jf *JobFactory) Run() {
	for i := 0; i < 100; i++ {
		go func() {
			for {
				if jf.outOfLimit {
					// Wait for a while before retrying
					time.Sleep(1 * time.Hour)
					jf.outOfLimit = false
				}

				job := <-jf.jobQueue
				// Process the job
				// For example, you can call a function to handle the job

				if err := jf.handler(job); err != nil {
					jf.PutJob(job) // Requeue the job if there was an error
					jf.outOfLimit = true
				}
			}
		}()
	}
}

func NewJobFactory() *JobFactory {
	return &JobFactory{
		jobQueue: make(chan *Job, 1000),
	}
}
