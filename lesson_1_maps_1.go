package main

import "fmt"

var people map[string]int

func init() {
	people = make(map[string]int)
}

// это расчитано на использование глобальной переменной?
// лучше передавать туда конкретный экземпляр для изменения
func AddPerson(p map[string]int, name string, age int) {
	p[name] = age
}

// и тут тоже, но я бы возвращаемое значение ещё поменял бы
// если человеку реально ещё 0 лет
func GetAge(p map[string]int, name string) (int, bool) {
	// это часто используемая конструкция
	// сразу проверяем есть ли элемент
	if age, ok := p[name]; ok {
		return age, ok
	}

	return 0, false

	// хотя if тут избыточен, можно просто
	// age, ok := p[name]
	// return age, ok
}

func DeletePerson(p map[string]int, name string) {
	// в общем и целом можно удалять смело без проверки
	// если элемента нет, то ошибки не будет
	delete(p, name)
}

// Вывод всех записей
func PrintAll(p map[string]int) {
	// Реализуйте вывод всех записей
	// через range
	for key, value := range p {
		fmt.Println(key, value)
	}
}

func main() {
	AddPerson(people, "Иван", 10)
	AddPerson(people, "Ирина", 34)
	AddPerson(people, "Мелхиседек", 999)
	AddPerson(people, "Егорушка", 0)
}
