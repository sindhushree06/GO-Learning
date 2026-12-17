package main

import (
	"fmt"
	"sync"
)

type Job struct {
	ID int
}

type Output struct {
	ID     int
	Result string
}

func worker(id int, jobs <-chan Job, outputs chan<- Output, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := range jobs {
		fmt.Printf("worker %d started job %d\n", id, i.ID)
		outputs <- Output{
			ID:     i.ID,
			Result: fmt.Sprintf("result of job %d", i.ID),
		}
		fmt.Printf("worker %d finished job %d\n", id, i.ID)
	}
}

func main() {
	numJobs := 6
	numWorkers := 2
	wg := sync.WaitGroup{}
	jobsChannel := make(chan Job, numJobs)
	outputsChannel := make(chan Output, numJobs)
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(i, jobsChannel, outputsChannel, &wg)
	}
	for i := 0; i < numJobs; i++ {
		jobsChannel <- Job{ID: i}
	}
	close(jobsChannel)
	wg.Wait()
	close(outputsChannel)
	for output := range outputsChannel {
		fmt.Printf("output received: %v\n", output)
	}
}
