/*
### SLICE TASK 3
# 1. Курс Go: Удаление элементов из слайса

Это задание поможет освоить работу со слайсами в Go, фокусируясь на операциях удаления элементов с учетом эффективности, порядка и управления памятью.

## Цели
- Научиться удалять элементы из слайса с сохранением и без сохранения порядка.
- Понять, как избежать утечек памяти при работе с указателями.
- Оптимизировать использование памяти слайса.
- Реализовать продвинутые операции (удаление дубликатов, фильтрация).

## Задание

### Часть 1: Базовое удаление
Реализуйте функции:
- `RemoveUnordered(s []T, i int) []T` — удаление без сохранения порядка.
- `RemoveOrdered(s []T, i int) []T` — удаление с сохранением порядка.

### Часть 2: Удаление по значению
Реализуйте функцию:
- `RemoveAllByValue(s []T, value T) []T` — удаление всех вхождений `value`.

### Часть 3: Работа с памятью
1. Обнуляйте удаленные элементы-указатели.
2. Сокращайте вместимость (`capacity`) слайса при сильном уменьшении размера.

### Часть 4: Дополнительные задачи
1. `RemoveDuplicates(s []T) []T` — удаление дубликатов.
2. `RemoveIf(s []T, predicate func(T) bool) []T` — удаление по условию.
package main

```
// RemoveUnordered удаляет элемент по индексу без сохранения порядка.
// Если индекс выходит за границы слайса, возвращает исходный слайс.
func RemoveUnordered[T any](s []T, i int) []T {
	// реализовать
	return s
}

// RemoveOrdered удаляет элемент по индексу с сохранением порядка.
// Если индекс выходит за границы слайса, возвращает исходный слайс.
func RemoveOrdered[T any](s []T, i int) []T {
	// реализовать
	return s
}

// RemoveAllByValue удаляет все вхождения указанного значения.
func RemoveAllByValue[T comparable](s []T, value T) []T {
	// реализовать
	return s
}

// RemoveDuplicates оставляет только уникальные элементы (сохраняет порядок).
func RemoveDuplicates[T comparable](s []T) []T {
	// реализовать
	return s
}

// RemoveIf удаляет элементы, удовлетворяющие условию predicate.
func RemoveIf[T any](s []T, predicate func(T) bool) []T {
	// реализовать
	return s
}

// RemoveOrderedWithNil удаляет элемент по индексу (для слайса указателей),
// обнуляя удаляемый элемент для предотвращения утечек памяти.
func RemoveOrderedWithNil[T any](s []*T, i int) []*T {
	//реализовать
	return s
}

// ShrinkCapacity сокращает вместимость слайса, если она превышает
// удвоенную длину после удаления элементов.
func ShrinkCapacity[T any](s []T) []T {
	//реализовать
	return s
}

func main() {
	//реализовать
}
```
*/

package main

// RemoveUnordered удаляет элемент по индексу без сохранения порядка.
// Если индекс выходит за границы слайса, возвращает исходный слайс.
func RemoveUnordered[T any](s []T, i int) []T {
	if i < 0 || i >= len(s) {
		return s
	}
	s[i] = s[len(s)-1]
	sNew := s[:len(s)-1]
	return sNew

	// можно сделать зануление, чтобы GC мог собрать элемент
	/* 
	var zero T
	last := len(s) - 1
	s[i] = s[last]
	s[last] = zero
	return s[:last]
	*/
}

// RemoveOrdered удаляет элемент по индексу с сохранением порядка.
// Если индекс выходит за границы слайса, возвращает исходный слайс.
func RemoveOrdered[T any](s []T, i int) []T {
	if i < 0 || i >= len(s) {
		return s
	}
	copy(s[i:], s[i+1:])
	var zero T
	s[len(s)-1] = zero
	return s[:len(s)-1]
	//другой вариант через return append(s[i:], s[i+1:]...)
	// без обнуления 
}

// RemoveAllByValue удаляет все вхождения указанного значения.
func RemoveAllByValue[T comparable](s []T, value T) []T {
	// это можно сделать через два указателя с мутацией исходного слайса
	write := 0
	for read:=0; read < len(s); read++ {
		if s[read] != value {
			s[write] = s[read]
			write++
		}
	} 
	//и занулим хвостик
	var zero T
	for j:=write; j < len(s); j++ {
		s[j] = zero
	}
	// clear(s[write:]) можно вот так занулить, клиар поставит зеро велью

	//вернуть нужно кусочек нового слайса с отобранными элементами
	return s[:write]
}

// RemoveDuplicates оставляет только уникальные элементы (сохраняет порядок).
func RemoveDuplicates[T comparable](s []T) []T {
	seen := make(map[T]struct{})
	write := 0
	for read:=0; read < len(s); read++ {
		// можно короче через for _, value := range s {
		value := s[read];
		if _, ok := seen[value]; ok {
    		continue
		}

		seen[value] = struct{}{}
		s[write] = s[read]
		write++
	}
	clear(s[write:])

	return s[:write]
}

// RemoveIf удаляет элементы, удовлетворяющие условию predicate.
func RemoveIf[T any](s []T, predicate func(T) bool) []T {
	if predicate == nil {
		return s
	}
	write := 0
	for read:=0; read < len(s); read++ {
		if !predicate(s[read]) {
			s[write] = s[read]
			write++
		}
	} 
	clear(s[write:])

	return s[:write]
}

// RemoveOrderedWithNil удаляет элемент по индексу (для слайса указателей),
// обнуляя удаляемый элемент для предотвращения утечек памяти.
func RemoveOrderedWithNil[T any](s []*T, i int) []*T {
	// моя функция уже вроде бы всё умеет, что нужно
	// если я правильно понял, что нужно
	return RemoveOrdered(s, i)
}

// ShrinkCapacity сокращает вместимость слайса, если она превышает
// удвоенную длину после удаления элементов.
func ShrinkCapacity[T any](s []T) []T {
	if cap(s) <= len(s) * 2 {
		return s
	}
	newSlice := make([]T, length)
	s = s[:len(s)]
	copy(newSlice, s)
	return newSlice
}

func main() {
	//реализовать
}
