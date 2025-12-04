package main

import "fmt"

func main() {
	jobs := make(chan int, 5)
	done := make(chan bool)

	go func() {
		for {
			job, more := <-jobs
			if more {
				fmt.Println("received job", job)
			} else {
				fmt.Println("received all jobs")
				done <- true
				return
			}
		}
	}()

	for i := 1; i <= 10; i++ {
		jobs <- i
		fmt.Println("sent job")
	}
	close(jobs)

	<-done

	_, ok := <-jobs
	fmt.Println("received more jobs", ok)
	// ok := <-jobs
	// fmt.Println(ok)
}
