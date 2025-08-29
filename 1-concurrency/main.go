package main

import (
	"fmt"
	"math/rand"
	"sync"
)

func main() {
	numberSliceCh := make(chan int, 10)
	squareSliceCh := make(chan int, 10)
	squareSlice := make([]int, 0, 10)
	defer close(numberSliceCh)
	defer close(squareSliceCh)
	var squareNum, squareNum1 int
	var wg sync.WaitGroup
	for range 10 {
		wg.Add(2)
		go func() {
			randomNum := rand.Intn(101)
			numberSliceCh <- randomNum
		}()
		wg.Done()
		go func() {
			num := <-numberSliceCh
			squareNum = num * num
			squareSliceCh <- squareNum
		}()
		wg.Done()

		squareNum1 = <-squareSliceCh
		squareSlice = append(squareSlice, squareNum1)

	}

	wg.Wait()

	for _, v := range squareSlice {
		fmt.Print(v, " ")
	}
}
