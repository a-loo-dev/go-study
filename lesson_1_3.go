package lesson1

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

var ErrUnsupported = errors.New("ой, похоже обновление недоступно")

// в задании сначала вот так Создать интерфейс `Device` с методами:
// - `UpdateOS(version string) error` — обновляет ОС устройства.
// а внизу просто UpdateOS(string)
// оба ведь работают, но что по беспрактисес? есть предпочтения
// или обоснованный вариант?

type Device interface {
	UpdateOS(string) error
	GetInfo() string
}

/* 2. Реализовать интерфейс для трех устройств:
    - **Смартфон** (`Smartphone`)
    - **Ноутбук** (`Laptop`)
    - **Умные часы** (`Smartwatch`)

### Требования
- Каждое устройство должно иметь:
    - Поле `OSVersion string` (текущая версия ОС).
    - Поле `Model string` (модель устройства).
- Методы:
    - `UpdateOS`:
        - Обновляет `OSVersion`.
        - Возвращает ошибку `ErrUnsupported`, если обновление невозможно.
    - `GetInfo`:
        - Возвращает строку в формате: `"Модель: [модель], ОС: [версия]"`.
- **Специфичные правила**:
    - Смартфон нельзя обновить, если текущая версия ОС ≥ `"12.0"`.
    - Ноутбук поддерживает только версии ОС с префиксом `"Windows"`.
    - Умные часы нельзя обновить, если новая версия короче 5 символов.
*/

type Smartphone struct {
	OSVersion string
	Model     string
}

// поменял на короткое название для единообразия методов
func (s *Smartphone) UpdateOS(version string) error {
	parts := strings.Split(s.OSVersion, ".")
	majorV, err := strconv.Atoi(parts[0])

	if err != nil {
		return ErrUnsupported
	}

	if majorV >= 12 {
		return ErrUnsupported
	}

	s.OSVersion = version

	return nil
}

// критично делать короткие имена переменных или можно длинные?
func (s Smartphone) GetInfo() string {
	return fmt.Sprintf("Модель: %s, ОС: %s", s.Model, s.OSVersion)
}

type Laptop struct {
	OSVersion string
	Model     string
}

func (l *Laptop) UpdateOS(version string) error {
	if !strings.HasPrefix(version, "Windows") {
		return ErrUnsupported
	}

	l.OSVersion = version
	return nil
}

func (l Laptop) GetInfo() string {
	return fmt.Sprintf("Модель: %s, ОС: %s", l.Model, l.OSVersion)
}

type Smartwatch struct {
	OSVersion string
	Model     string
}

func (sw *Smartwatch) UpdateOS(version string) error {
	if utf8.RuneCountInString(version) < 5 {
		return ErrUnsupported
	}

	sw.OSVersion = version
	return nil
}

func (sw Smartwatch) GetInfo() string {
	return fmt.Sprintf("Модель: %s, ОС: %s", sw.Model, sw.OSVersion)
}

// немного импровизации
func UpdateDevice(device Device, version string) error {
	return device.UpdateOS(version)
}
