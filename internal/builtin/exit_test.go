package builtin

import (
	"errors"
	"strings"
	"testing"
)

func TestExitReturnsExitRequestWithDefaultZero(t *testing.T) {
	exitFn, ok := Lookup("exit")
	if !ok {
		t.Fatal("exit is not registered as a builtin")
	}
	var out strings.Builder
	err := exitFn([]string{"exit"}, &out, &out)
	var req ExitRequest
	if !errors.As(err, &req) {
		t.Fatalf("error = %v, want an ExitRequest the loop can unwrap", err)
	}
	if req.Code != 0 {
		t.Errorf("Code = %d, want 0", req.Code)
	}
}

func TestExitCarriesTheRequestedCode(t *testing.T) {
	exitFn, _ := Lookup("exit")
	var out strings.Builder
	err := exitFn([]string{"exit", "3"}, &out, &out)
	var req ExitRequest
	if !errors.As(err, &req) {
		t.Fatalf("error = %v, want ExitRequest", err)
	}
	if req.Code != 3 {
		t.Errorf("Code = %d, want 3", req.Code)
	}
}

func TestExitRejectsNonNumericCode(t *testing.T) {
	exitFn, _ := Lookup("exit")
	var out strings.Builder
	err := exitFn([]string{"exit", "abc"}, &out, &out)
	var req ExitRequest
	if errors.As(err, &req) {
		t.Fatal("exit abc produced an ExitRequest, want a plain error so the shell keeps running")
	}
	if err == nil {
		t.Error("exit abc returned nil, want an error")
	}
}
