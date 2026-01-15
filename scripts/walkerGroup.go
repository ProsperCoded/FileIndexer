package main

import (
	"fmt"
	"sync"
)

func main() {
	// Create a WaitGroup to manage goroutines
	var wg sync.WaitGroup

	// Number of worker goroutines
	numWorkers := 3

	// Channel to send work
	jobs := make(chan int, 10)

	// Add workers to the wait group
	wg.Add(numWorkers)

	// Start worker goroutines
	for i := 1; i <= numWorkers; i++ {
		go worker(i, jobs, &wg)
	}

	// Send jobs to workers
	for j := 1; j <= 10; j++ {
		jobs <- j
	}

	// Close the channel to signal no more jobs
	close(jobs)

	// Wait for all workers to finish
	wg.Wait()

	fmt.Println("All workers completed!")
}

func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
	// Ensure we mark this goroutine as done when it exits
	defer wg.Done()

	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job)
	}

	fmt.Printf("Worker %d finished\n", id)
}
