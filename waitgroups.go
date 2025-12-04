package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int) {
	fmt.Printf("Worker %d starting\n", id)

	time.Sleep(time.Second)
	fmt.Printf("Worker %d done\n", id)
}

func main() {
	var wg sync.WaitGroup

    // First way
	// for i := 1; i <= 5; i++ {
	// 	wg.Go(func() {
	// 		worker(i)
	// 	})
	// }
	// wg.Wait()

	// Second way
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done() // откладывает выполнение на конец функции
			worker(i)
		}()
	}
	wg.Wait()
}
