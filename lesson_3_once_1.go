package main

import (
	"fmt"
	"sync"
)

// Connection имитирует подключение к БД.
type Connection struct {
	Name string
}

func connect() *Connection {
	fmt.Println("Создаём подключение к БД")
	return &Connection{Name: "study"}
}

type Database struct {
	once sync.Once
	conn *Connection
}

func (db *Database) GetConnection() *Connection {
	db.once.Do(func() {
		db.conn = connect()
	})

	return db.conn
}

func main() {
	var db Database
	var wg sync.WaitGroup
	wg.Add(5)
	for i:=0; i<5; i++ {
		go func() {
			defer wg.Done()
			conn := db.GetConnection()
			fmt.Printf("%p\n", conn)
		}()
	}
	wg.Wait()
}
