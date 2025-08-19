package main

import (
	"fmt"
	"sync"
	"time"
)

func counteven(wg *sync.WaitGroup) {
	t := time.Now()
	fmt.Printf("counteven() started : %v\n", t)
	for i := 0; i <= 10; i += 2 {
		fmt.Println(i)
	}
	fmt.Println(time.Since(t))
	wg.Done()
}
func countuneven(wg *sync.WaitGroup) {
	t := time.Now()
	fmt.Printf("countuneven() started : %v\n", t)
	for i := 1; i < 10; i += 2 {
		fmt.Println(i)
	}
	fmt.Println(time.Since(t))
	wg.Done()
}
func file1(wg *sync.WaitGroup) {
	t := time.Now()
	fmt.Printf("file1 started : %v\n", t)
	time.Sleep(time.Second)
	fmt.Printf("file1 dur : %v\n", time.Since(t))
	wg.Done()
}
func file2(wg *sync.WaitGroup) {
	t := time.Now()
	fmt.Printf("file2 started : %v\n", t)
	time.Sleep(2 * time.Second)
	fmt.Printf("file2 dur : %v\n", time.Since(t))
	wg.Done()
}
func file3(wg *sync.WaitGroup) {
	t := time.Now()
	fmt.Printf("file3 started : %v\n", t)
	time.Sleep(500 * time.Millisecond)
	fmt.Printf("file3 dur : %v\n", time.Since(t))
	wg.Done()
}

func main() {
	t := time.Now()
	var wg sync.WaitGroup
	wg.Add(1)
	go counteven(&wg)
	wg.Add(1)
	go countuneven(&wg)
	wg.Add(1)
	t = time.Now()
	go file1(&wg)
	wg.Add(1)
	go file2(&wg)
	t = time.Now()
	wg.Add(1)
	t = time.Now()
	go file3(&wg)
	wg.Wait()
	fmt.Printf("since main() started : %v", time.Since(t))

}
