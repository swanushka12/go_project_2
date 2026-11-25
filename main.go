package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	for i := range data {
		data[i] = rand.Intn(1_000_000) + 1
	}

	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for _, value := range data[1:] {
		if value > maxValue {
			maxValue = value
		}
	}

	return maxValue
}

// maxChunks finds the maximum using CHUNKS.
// It returns 0 for an empty slice.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	var waitGroup sync.WaitGroup
	chunkMaxValues := make([]int, CHUNKS)
	minInt := -int(^uint(0)>>1) - 1
	for index := range chunkMaxValues {
		chunkMaxValues[index] = minInt
	}

	for chunkIndex := 0; chunkIndex < CHUNKS; chunkIndex++ {
		start := chunkIndex * len(data) / CHUNKS
		end := (chunkIndex + 1) * len(data) / CHUNKS

		waitGroup.Add(1)
		go func(index int, chunk []int) {
			defer waitGroup.Done()
			if len(chunk) > 0 {
				chunkMaxValues[index] = maximum(chunk)
			}
		}(chunkIndex, data[start:end])
	}

	waitGroup.Wait()
	return maximum(chunkMaxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	startTime := time.Now()
	maxValue := maximum(data)
	elapsed := time.Since(startTime).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxValue, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	startTime = time.Now()
	maxValue = maxChunks(data)
	elapsed = time.Since(startTime).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxValue, elapsed)
}
