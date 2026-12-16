package main

import (
	"fmt"
	"strings"
	"sort"
)

type WordCount struct {
	Word string
	Count int
}

// WordFrequency принимает строку текста и возвращает map с частотой слов.
func WordFrequency(text string) map[string]int {
	words := strings.Fields(text) // слайс с кусочками
	freq := make(map[string]int) // мапочка
	for _, w := range words {
		freq[w]++
	}
	
	return freq
}

// PrintWordFrequency выводит частотный анализ слов, отсортированный по убыванию частоты.
func PrintWordFrequency(freqMap map[string]int) {
	wc := make([]WordCount, 0, len(freqMap)) // wc))))) 
	// мы заранее знаем длину, можем сразу резервнуть память
	for w, f := range freqMap {
		wc = append (wc, WordCount{
			Word: w,
			Count: f, 
		})
	}
	sort.Slice(wc, func (i, j int) bool {
		// решил добавить сортировочку по алфавиту, если значения одинаковые
		if wc[i].Count == wc[j].Count {
			return wc[i].Word < wc[i].Word 
		}

		return wc[i].Count > wc[j].Count
	})
	return wc
}

func main() {
	text := "golang is great and golang is fast"
	fmt.Println(PrintWordFrequency(WordFrequency(text)))
}