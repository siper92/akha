package utils

import (
	"fmt"
	"os"
)

type Code int

const (
	RunErrorCode Code = iota + 1
	RunWarningCode
	RunInfoCode
	RunDebugCode
)

func MustVal[T any](res T, errV error) T {
	if errV != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", errV)
		os.Exit(int(RunErrorCode))
	}

	return res
}

func StopRun[T any](res T, err error) T {
	return MustVal(res, err)
}

func RunPanic(mes string, args ...any) {
	panic(fmt.Sprintf(mes, args...))
}

func StopOnError(err error) {
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(int(RunErrorCode))
	}
}
