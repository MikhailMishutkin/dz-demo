package main

import (
	"fmt"
	"math/rand"
	"sync"
)

func main() {
	numberSliceCh := make(chan int, 1)
	squareSliceCh := make(chan int, 10)
	randomNumberSlice := make([]int, 0, 10)
	squareSlice := make([]int, 0, 10)

	var squareNum, squareNum1, randomNum int
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		for range 10 {
			randomNum = rand.Intn(101)
			randomNumberSlice = append(randomNumberSlice, randomNum)
		}
		for _, v := range randomNumberSlice {
			//fmt.Println(v, 1)
			numberSliceCh <- v
		}
		defer close(numberSliceCh)
	}()

	go func() {
		defer wg.Done()
		for v := range numberSliceCh {
			//fmt.Println(v, 2)

			squareNum = v * v
			squareSliceCh <- squareNum
		}
		defer close(squareSliceCh)
	}()

	for v := range squareSliceCh {
		squareNum1 = v
		squareSlice = append(squareSlice, squareNum1)
	}
	wg.Wait()
	for _, v := range squareSlice {
		fmt.Print(v, " ")
	}
}
