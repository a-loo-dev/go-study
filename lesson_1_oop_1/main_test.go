package main

import (
	"fmt"
	"testing"
)

func TestCarStartEngine(t *testing.T) {
	// Arrange
	car := Car{
		Brand: "ChanGun", // какое время, такие и бренды =D
	}

	// Act
	err := car.StartEngine()

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка ох ох ох: %v", err)
	}

	if !car.GetEngineStatus() {
		t.Error("не завелось")
	}
}

func TestCarStartEngineAlreadyRunning(t *testing.T) {
	// Arrange
	car := Car{Brand: "ХонгЧи"}

	if err := car.StartEngine(); err != nil {
		t.Fatalf("что-то пошло не так: %v", err)
	}

	// Act
	err := car.StartEngine()

	// Assert
	if err != ErrEngineAlreadyRunning {
		t.Errorf("ожидали %v, получили %v",
			ErrEngineAlreadyRunning, err)
	}

	if !car.GetEngineStatus() {
		t.Error("двигатель должен остаться запущенным")
	}
}

func TestCarStopEngine(t *testing.T) {
	// Arrange
	car := Car{}
	if err := car.StartEngine(); err != nil {
		t.Fatalf("не удалось запустить двигатель: %v", err)
	}

	// Act
	err := car.StopEngine()

	// Assert
	if err != nil {
		t.Fatalf("StopEngine() вернул ошибку: %v", err)
	}
	if car.GetEngineStatus() {
		t.Error("после остановки двигатель всё ещё работает")
	}
}

func TestCarStopEngineAlreadyOff(t *testing.T) {
	// Arrange
	car := Car{}

	// Act
	err := car.StopEngine()

	// Assert
	if err != ErrEngineOff {
		t.Errorf("StopEngine() вернул %v, ожидали %v", err, ErrEngineOff)
	}
	if car.GetEngineStatus() {
		t.Error("двигатель должен остаться выключенным")
	}
}

func TestTruck(t *testing.T) {
	truck := Truck{cargoCapacity: 12.5}
	if got := truck.GetCargoCapacity(); got != 12.5 {
		t.Errorf("грузоподъёмность %v, ожидали 12.5", got)
	}
	if got := truck.Honk(); got != "Honk Honk!" {
		t.Errorf("неверный сигнал грузовика: %q", got)
	}
	if got := truck.Car.Honk(); got != "Beep beep!" {
		t.Errorf("неверный сигнал встроенного Car: %q", got)
	}
}

func TestElectricCarStartEngine(t *testing.T) {
	// можно заюзать анонимную структуру, чтобы проверить набор значений
	tt := []struct {
		charge  int // входное значение заряда
		wantErr error // ошибка, которую ожидаем
		wantOn  bool // состояние двигателя ожидаемое
	}{
		{0, ErrLowBattery, false},
		{4, ErrLowBattery, false},
		{5, ErrLowBattery, false},
		{6, nil, true},
		{50, nil, true},
		{100, nil, true},
	}

	// ну и перебираем это всё
	for _, tc := range tt {
		// используем Run для вложенных тестов
		t.Run(fmt.Sprintf("%d%%", tc.charge), func(t *testing.T) {

			car := ElectricCar{batteryLevel: tc.charge}
			var v Vehicle = &car // заодно полиморфизм проверим

			if got := car.GetBatteryLevel(); got != tc.charge {
				t.Fatalf("заряд %d, ожидали %d", got, tc.charge)
			}
			if err := v.StartEngine(); err != tc.wantErr {
				t.Errorf("StartEngine() вернул %v, ожидали %v", err, tc.wantErr)
			}
			if got := car.GetEngineStatus(); got != tc.wantOn {
				t.Errorf("состояние двигателя %t, ожидали %t", got, tc.wantOn)
			}
		})
	}
}

// проверим ещё разные типы автомобилей
func TestVehicle(t *testing.T) {
	// делаем табличку
	tt := []struct {
		brand   string
		vehicle Vehicle
	}{
		{"BMW", &Car{Brand: "BMW"}},
		{"МАН", &Truck{Car: Car{Brand: "МАН"}}},
		{"Лисян", &ElectricCar{Car: Car{Brand: "Лисян"}, batteryLevel: 80}},
	}

	for _, tc := range tt {
		// прогоняем как вложенные тесты
		t.Run(tc.brand, func(t *testing.T) {
			v := tc.vehicle
			if err := v.StartEngine(); err != nil {
				t.Fatalf("ошибка запуска: %v", err)
			}
			if err := v.StartEngine(); err != ErrEngineAlreadyRunning {
				t.Errorf("повторный запуск вернул %v, ожидали %v", err, ErrEngineAlreadyRunning)
			}
			if got, want := v.GetInfo(), "Марка: "+tc.brand+", двигатель запущен: true"; got != want {
				t.Errorf("после запуска получили %q, ожидали %q", got, want)
			}
			if err := v.StopEngine(); err != nil {
				t.Fatalf("ошибка остановки: %v", err)
			}
			if got, want := v.GetInfo(), "Марка: "+tc.brand+", двигатель запущен: false"; got != want {
				t.Errorf("после остановки получили %q, ожидали %q", got, want)
			}
		})
	}
}
