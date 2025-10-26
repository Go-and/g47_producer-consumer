package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// Создаем канал с буфером для обмена данными
	dataChannel := make(chan int, 5) // Буфер на 5 элементов
	// Канал для сигнала остановки
	done := make(chan struct{})
	var wg sync.WaitGroup

	// Producer
	wg.Add(1)
	go func() {
		defer wg.Done() // Уменьшаем счетчик при завершении
		defer close(dataChannel) // Закрываем канал после завершения

		for i := 0; i < 10; i++ {
			select {
			case <-done: // Проверяем сигнал остановки
				fmt.Println("Producer: остановлен")
				return
			default:
				// Имитируем работу
				time.Sleep(100 * time.Millisecond)
				fmt.Printf("Producer: отправлено %d\n", i)
				
				// Отправляем данные в канал
				dataChannel <- i
			}
		}
		fmt.Println("Producer: завершил работу")
	}()

	// Consumer
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done: // Проверяем сигнал остановки
				fmt.Println("Consumer: остановлен")
				return
			case data, ok := <-dataChannel:
				if !ok { // Канал закрыт и пуст
					fmt.Println("Consumer: канал закрыт")
					return
				}
				// Имитируем обработку
				time.Sleep(250 * time.Millisecond)
				fmt.Printf("Consumer: обработано %d\n", data)
			}
		}
	}()

	// Даем время на работу
	time.Sleep(2 * time.Second)
	
	// Сигнал для остановки
	close(done)
	
	// Ожидаем завершения горутин
	wg.Wait()
	fmt.Println("Программа завершена")
}