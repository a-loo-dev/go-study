package main

import (
	"fmt"
	"sync"
	"time"
)

// Имитируем загрузку комментариев и возвращаем ID их авторов.
func loadComments() []int {
	fmt.Println("Загружаем комментарии")
	time.Sleep(3 * time.Second)
	fmt.Println("Комментарии загружены")
	return []int{1, 2, 3}
}

func loadUser(id int) {
	fmt.Printf("Загружаем данные пользователя %d\n", id)
	time.Sleep(2 * time.Second)
	fmt.Printf("Данные пользователя %d загружены\n", id)
}

func loadSession() string {
	// Замени значение на "", чтобы проверить сценарий без сессии.
	const sessionID = "session-123"

	fmt.Println("Загружаем сессию")
	time.Sleep(time.Second)
	fmt.Printf("Получен ID сессии %q\n", sessionID)
	return sessionID
}

func loadAttachments(sessionID string) {
	fmt.Printf("Загружаем вложения для сессии %q\n", sessionID)
	time.Sleep(2 * time.Second)
	fmt.Printf("Вложения для сессии %q загружены\n", sessionID)
}

func main() {
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		for _, userID := range loadComments() {
			wg.Add(1)
			go func() {
				defer wg.Done()
				loadUser(userID)
			}()
		}
	}()

	go func() {
		defer wg.Done()
		sessionID := loadSession()
		if sessionID != "" {
			loadAttachments(sessionID)
		}
	}()

	wg.Wait()
}
