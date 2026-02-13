package basics

import "fmt"

const maxResult = 1_000_000

type divideError struct {
	arg1    int
	arg2    int
	message string
}

func (e *divideError) Error() string {
	return fmt.Sprintf("%d - %d - %s", e.arg1, e.arg2, e.message)
}

func DivideSimpleErrorHandling(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	res := a / b

	if res > 1_000_000 {
		return 0, fmt.Errorf("the result is too big")
	}

	return res, nil
}

func DivideSimpleErrorHandlingWithContext(a, b int) (int, error) {
	if b == 0 {
		return 0, &divideError{a, b, "cannot divide by zero"}
	}
	res := a / b

	if res > maxResult {
		return 0, &divideError{a, b, "the result is too big"}
	}

	return res, nil
}
