package basics

import "testing"

func TestDivideSimple(t *testing.T) {
	got, err := DivideSimpleErrorHandling(6, 3)

	if got != 2 && err == nil {
		t.Errorf("DivideSimpleErrorHandling(6,3) = %d; want 2", got)
	}

	gotBig, errBig := DivideSimpleErrorHandling(6_000_000, 3)

	if gotBig != 0 && errBig == nil {
		t.Errorf("DivideSimpleErrorHandling(6_000_000, 3) = %v; want Error", gotBig)
	}
}

func TestDivideSimpleErrorHandlingWithContext_Success(t *testing.T) {
	res, err := DivideSimpleErrorHandlingWithContext(10, 2)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res != 5 {
		t.Fatalf("expected 5, got %d", res)
	}
}

func TestDivideSimpleErrorHandlingWithContext_Fail(t *testing.T) {
	res, err := DivideSimpleErrorHandlingWithContext(10, 0)

	if res != 0 && err == nil {
		t.Fatalf("expected error, but got nil")
	}
}
