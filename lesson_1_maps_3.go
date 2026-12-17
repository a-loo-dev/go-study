package main

import "fmt"

// FilterByValue возвращает новую map, содержащую только элементы,
// значения которых присутствуют в allowedValues.
func FilterByValue(m map[int]string, allowedValues []string) map[int]string {
	// Преобразовать allowedValues в set для быстрой проверки
	// Создать новую map и заполнить её подходящими элементами

	// знаем длину, выделяем сразу память
	allowedValuesSet := make(map[string]struct{}, len(allowedValues))
	resultMap := make(map[int]string)
	for _, v := range allowedValues {
		allowedValuesSet[v] = struct{}{}
	}

	for k, v := range m {
		if _, ok := allowedValuesSet[v]; ok {
			resultMap[k] = v
		}
	}

	return resultMap
}

// InvertMap меняет ключи и значения местами.
// Если значения исходной map не уникальны, возвращает ошибку.
func InvertMap(m map[string]int) (map[int]string, error) {
	// Проверять уникальность значений
	// При обнаружении дубликата вернуть ошибку с описанием конфликта

	resultMap := make(map[int]string)

	for kstr, vint := range m {
		if existingKey, ok := resultMap[vint]; ok {
			return nil, fmt.Errorf("дублирующееся значение %d для ключей %s и %s",
				vint, kstr, existingKey)
		}

		resultMap[vint] = kstr
	}

	return resultMap, nil
}

// небольшая импровизация, если бы нужно было собрать все значения под повторяющийся ключ
func GroupByAge(m map[string]int) map[int][]string {
	result := make(map[int][]string)
	for name, age := range m {
		result[age] = append(result[age], name)
	}
	return result
}
