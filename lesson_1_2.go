package lesson1

import (
	"errors"
	"math/rand"
)

var (
	ErrInvalidAmount       = errors.New("некорректная сумма платежа")
	ErrProviderUnavailable = errors.New("провайдер недоступен")
)

// PaymentProcessor описывает обработку платежа банком.
type PaymentProcessor interface {
	ProcessPayment(amount float64) error
}

type Sberbank struct {
	APIKey string
}

func (s Sberbank) ProcessPayment(amount float64) error {
	if amount > 0 {
		return nil
	}

	return ErrInvalidAmount
}

type Tbank struct {
	APIKey string
}

func (t Tbank) ProcessPayment(amount float64) error {
	// можно наоборот (как-то там это называется, типа ранний возврат)
	if amount <= 0 {
		return ErrInvalidAmount
	}

	//типа если нужно будет добавить другие условия, то это удобнее
	// или читабельнее

	return nil
}

type Alfabank struct {
	APIKey string
}

func (a Alfabank) ProcessPayment(amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	if rand.Intn(100) < 30 {
		return ErrProviderUnavailable
	}

	return nil
}

// решил немного применить свои разработки)))
var bank PaymentProcessor = Sberbank{APIKey: "пам-па-рам777"}

func LetsPay(bank PaymentProcessor, amount float64) error {
	return bank.ProcessPayment(amount)
}
