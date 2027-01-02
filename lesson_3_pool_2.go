package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"encoding/json"
)

// Пример тела запроса:
// {"name":"Анна","items":["чай","кофе"],"metadata":{"city":"Казань"}}
type RequestData struct {
	Name     string            `json:"name"`
	Items    []string          `json:"items"`
	Metadata map[string]string `json:"metadata"`
}

var requestPool = sync.Pool{
	New: func() any {
		rd := &RequestData{}
		rd.Items = make([]string, 0, 16)
		rd.Metadata = make(map[string]string)

		return rd
	},
}

func (d *RequestData) Reset() {
	d.Name = ""
	clear(d.Items)
	d.Items = d.Items[:0]
	clear(d.Metadata)
}

const maxItemsCapacity = 1024

func (d *RequestData) Reset() {
    d.Name = ""

    // ситуация, если приходит аномально большой объём данных
    // тогда не вохзвращаем в пул, а создаём короткий и уже его возвращаем в пул
    if cap(d.Items) > maxItemsCapacity {
        d.Items = make([]string, 0, 16)
    } else {
        clear(d.Items)
        d.Items = d.Items[:0]
    }

    clear(d.Metadata)
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	rd := requestPool.Get().(*RequestData)
	defer requestPool.Put(rd)
	defer rd.Reset()

	err := json.NewDecoder(r.Body).Decode(rd)

	if err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(rd)

	if err != nil {
		log.Printf("ошибка отправки: %v", err)
	}
}

func main() {
	http.HandleFunc("/", handleRequest)
	fmt.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
