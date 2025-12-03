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

	// Инициализируем генератор случайных чисел
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Создаем слайс нужного размера
	data := make([]int, size)

	// Заполняем слайс случайными числами
	for i := 0; i < size; i++ {
		// Генерируем положительные числа от 0 до size
		data[i] = r.Intn(size)
	}

	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	if len(data) == 1 {
		return data[0]
	}

	max := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	} // если передан пустой слайс, возвращаем 0
	if len(data) < CHUNKS {
		return maximum(data)
	} //если элементов меньше чем CHUNKS (8), не имеет смысла делить на части - просто находим максимум обычным способом

	var wg sync.WaitGroup           // создаем структуру для ожидания завершения всех горутин
	results := make([]int, CHUNKS)  //создаем слайс для хранения результатов от каждой горутины (8 элементов)
	chunkSize := len(data) / CHUNKS // вычисляем размер каждой части (пример: 100 элементов / 8 = 12)

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		start, end := i*chunkSize, (i+1)*chunkSize
		if i == CHUNKS-1 {
			end = len(data)
		}

		go func(idx int, chunk []int) {
			defer wg.Done()
			results[idx] = maximum(chunk)
		}(i, data[start:end])
	}

	wg.Wait()
	return maximum(results)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	// Генерируем данные
	start := time.Now()
	data := generateRandomElements(SIZE)
	genTime := time.Since(start)

	fmt.Printf("Время генерации: %d мс\n\n", genTime.Microseconds())

	// Поиск максимума в один поток
	fmt.Println("Ищем максимальное значение в один поток")
	start = time.Now()
	max := maximum(data)
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n\n", max, elapsed.Microseconds())

	// Поиск максимума в несколько потоков
	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", max, elapsed.Microseconds())
}
