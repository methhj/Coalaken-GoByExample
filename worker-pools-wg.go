package main

import (
	"fmt"
	"sync"
	"time"
)

func wgWorker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Println("w", id, "js", j)
		time.Sleep(time.Second)
		fmt.Println("w", id, "jf", j)
		results <- j * 2
	}
}

func main() {
	const jobNum = 5
	jobs := make(chan int)
	results := make(chan int, jobNum)

	var wg sync.WaitGroup
	for w := 1; w <= jobNum; w++ {
		wg.Go(func() {
			wgWorker(w, jobs, results)
		})
	}

	for j := 1; j <= jobNum; j++ {
		jobs <- j
	}
	close(jobs)
	wg.Wait()
	close(results)
	for r := range results {
		fmt.Println("result", r)
	}

}
