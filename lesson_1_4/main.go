package main

import "fmt"

type MyStruct struct {
    MyInt int
}

func func1() MyStruct {
    return MyStruct{MyInt: 1}
}

func func2() *MyStruct {
    return &MyStruct{}
}

func func3(s *MyStruct) {
    s.MyInt = 333
}

func func4(s MyStruct) {
    s.MyInt = 923
}

func func5() *MyStruct {
    return nil
}

func main() {
    ms1 := func1() // MyStruct
    fmt.Println(ms1.MyInt) // выведет 1

    ms2 := func2() // *MyStruct
    fmt.Println(ms2.MyInt) // nil? паника? zero value, то есть ноль? думаю, что 0

    func3(ms2) // передали указатель *MyStruct для ms2 и изменили поле на 333
    fmt.Println(ms2.MyInt) // получается, что 333

    func4(ms1) // а тут по значению, значит не изменится снаружи
    fmt.Println(ms1.MyInt) // выходит, что 1

    ms5 := func5() // вернули nil
    fmt.Println(ms5.MyInt) // на nil нельзя брать поле
}