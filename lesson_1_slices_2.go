SLICE TASK 2
# Задание: Анализ и исправление кода на Go

Это задание направлено на понимание работы срезов, функций и передачи данных в Go.  
**Ваша задача:**
1. **Проанализировать вывод программ** и объяснить поведение кода.
2. **Исправить код** так, чтобы достигался корректный результат (в некоторых случаях требуется несколько решений)


### 1.// Версия 1.21
```
package main

import (
	"fmt"
)

func main() {
	var numbers []*int
	for _, value := range []int{10, 20, 30, 40} {
		newValue = value
		numbers = append(numbers, &newValue)
		//либо можно типа брать индекс i (вместо _)
		// и потом брать адрес конкретного элементм слайса 
		// сохраняем сначала values := []int{10, 20, 30, 40}
		// а потом values[i]
	}
	for _, number := range numbers {
		fmt.Println("d", *number)
	}
}
```
----
### 2.
```
package main

import (
	"fmt"
	"strings"
)

func chengeSlice(arr []string) {
	arr[0] = "Goodbye"
}

func appendSomeData(arr *[]string) {
	*arr = append(*arr, "!")
}
// или нужно делать return append(arr, "!")
// и в main someSlice = appendSomeData(someSlice)

func main() {
	someSlice := []string{"Hello", "World"}
	chengeSlice(someSlice)
	appendSomeData(&someSlice)
	fmt.Println(strings.Join(someSlice, ""))
}
```
----
### 3.
```
package main

import "fmt"

func test(testSlice []string) {
	testSlice = append(testSlice, "Пока")
	//либо нужно сделать return и в main сохранить в testSlice
	// либо передаём указатель testSlice *[]string
	// в main test(&testSlice)
}
func main() {
	testSlice := make([]string, 0, 3)
	testSlice = append(testSlice, "Привет")
	testSlice = append(testSlice, "Привет")
	test(testSlice)
	fmt.Println(testSlice)
}
```
----
### 4.
```
package main

import "fmt"

func main() {
	first := []int{10, 20, 30, 40}
	second := make([]*int, len(first))
	for i, v := range first {
		second[i] = &v
		// тут убираем v, используем только i
		// и second[i] = &first[i]
	}
	fmt.Println(*second[0], *second[1])
}
```
----
### 5.
```
package main

import (
	"fmt"
)

func main() {
	slice := make([]string, 3, 4)
	fmt.Println(slice)

	appendSlice(slice)
	fmt.Println(slice)

	mutareSlice(slice)
	fmt.Println(slice)
}

func appendSlice(slice []string) {
	// по классике, нужен return и в main сохраняем slice = appendSlice(slice)
	slice = append(slice, "privet")
}
func mutareSlice(slice []string) {
	slice[0] = "vasya"
}
```