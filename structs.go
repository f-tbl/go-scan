package goscan

import (
	"fmt"
	"reflect"
	"strings"
	"unsafe"
)

func ScanStruct[T any](value any) (T, error) {
	var input T

	destV := reflect.ValueOf(&input).Elem()
	if destV.Kind() != reflect.Struct {
		return input, fmt.Errorf("T debe ser una struct")
	}

	sourceV := reflect.ValueOf(value)
	if !sourceV.IsValid() {
		return input, fmt.Errorf("value no puede ser nil")
	}

	for sourceV.Kind() == reflect.Ptr {
		if sourceV.IsNil() {
			return input, fmt.Errorf("value no puede ser nil")
		}
		sourceV = sourceV.Elem()
	}

	if sourceV.Kind() != reflect.Struct {
		return input, fmt.Errorf("value debe ser una struct")
	}

	if !sourceV.CanAddr() {
		copyV := reflect.New(sourceV.Type()).Elem()
		copyV.Set(sourceV)
		sourceV = copyV
	}

	destT := destV.Type()
	destFields := make(map[string]int, destT.NumField())
	for i := 0; i < destT.NumField(); i++ {
		destFields[strings.ToLower(destT.Field(i).Name)] = i
	}

	sourceT := sourceV.Type()
	setFields := make(map[string]bool, destT.NumField())
	for i := 0; i < sourceT.NumField(); i++ {
		sourceField := sourceT.Field(i)
		destIndex, ok := destFields[strings.ToLower(sourceField.Name)]
		if !ok {
			continue
		}

		destField := destT.Field(destIndex)
		if destField.Type != sourceField.Type {
			continue
		}

		if err := setValue(destV.Field(destIndex), sourceV.Field(i)); err != nil {
			return input, err
		}

		setFields[destField.Name] = true
	}

	for i := 0; i < destT.NumField(); i++ {
		field := destT.Field(i)
		if !setFields[field.Name] {
			return input, fmt.Errorf("campo %s no fue seteado", field.Name)
		}
	}

	return input, nil
}

func setValue(target reflect.Value, source reflect.Value) error {
	if target.Type() != source.Type() {
		return fmt.Errorf("tipos incompatibles: %s != %s", target.Type(), source.Type())
	}

	if target.CanSet() && source.CanInterface() {
		target.Set(source)
		return nil
	}

	if !target.CanAddr() {
		return fmt.Errorf("target no es addressable")
	}

	if !source.CanAddr() {
		return fmt.Errorf("source no es addressable")
	}

	writableTarget := reflect.NewAt(
		target.Type(),
		unsafe.Pointer(target.UnsafeAddr()),
	).Elem()

	readableSource := source
	if !source.CanInterface() {
		readableSource = reflect.NewAt(
			source.Type(),
			unsafe.Pointer(source.UnsafeAddr()),
		).Elem()
	}

	writableTarget.Set(readableSource)
	return nil
}
