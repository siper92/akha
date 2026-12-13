package utils

import (
	"reflect"
)

func DeepCompareObjects(a, b any) bool {
	return reflect.DeepEqual(a, b)
}
