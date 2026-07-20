package echo

import (
	"encoding"
	"encoding/json"
	"time"
)

type BindingError struct {
	Field string `json:"field"`
	*HTTPError

	Values []string `json:"-"`
}

func NewBindingError(sourceParam string, values []string, message string, err error) error {
	_ = "STUB: not implemented"
	return nil
}

func (be *BindingError) Error() string { _ = "STUB: not implemented"; return "" }

func (be *BindingError) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

type ValueBinder struct {
	ValueFunc func(sourceParam string) string

	ValuesFunc func(sourceParam string) []string

	ErrorFunc func(sourceParam string, values []string, message string, internalError error) error
	errors    []error

	failFast bool
}

func QueryParamsBinder(c *Context) *ValueBinder { _ = "STUB: not implemented"; return nil }

func PathValuesBinder(c *Context) *ValueBinder { _ = "STUB: not implemented"; return nil }

func FormFieldBinder(c *Context) *ValueBinder { _ = "STUB: not implemented"; return nil }

func (b *ValueBinder) FailFast(value bool) *ValueBinder { _ = "STUB: not implemented"; return nil }

func (b *ValueBinder) setError(err error) { _ = "STUB: not implemented"; return }

func (b *ValueBinder) BindError() error { _ = "STUB: not implemented"; return nil }

func (b *ValueBinder) BindErrors() []error { _ = "STUB: not implemented"; return nil }

func (b *ValueBinder) CustomFunc(sourceParam string, customFunc func(values []string) []error) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustCustomFunc(sourceParam string, customFunc func(values []string) []error) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) customFunc(sourceParam string, customFunc func(values []string) []error, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) String(sourceParam string, dest *string) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustString(sourceParam string, dest *string) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Strings(sourceParam string, dest *[]string) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustStrings(sourceParam string, dest *[]string) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) BindUnmarshaler(sourceParam string, dest BindUnmarshaler) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustBindUnmarshaler(sourceParam string, dest BindUnmarshaler) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) JSONUnmarshaler(sourceParam string, dest json.Unmarshaler) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustJSONUnmarshaler(sourceParam string, dest json.Unmarshaler) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) TextUnmarshaler(sourceParam string, dest encoding.TextUnmarshaler) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustTextUnmarshaler(sourceParam string, dest encoding.TextUnmarshaler) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) BindWithDelimiter(sourceParam string, dest any, delimiter string) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustBindWithDelimiter(sourceParam string, dest any, delimiter string) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) bindWithDelimiter(sourceParam string, dest any, delimiter string, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Int64(sourceParam string, dest *int64) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustInt64(sourceParam string, dest *int64) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Int32(sourceParam string, dest *int32) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustInt32(sourceParam string, dest *int32) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Int16(sourceParam string, dest *int16) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustInt16(sourceParam string, dest *int16) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Int8(sourceParam string, dest *int8) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustInt8(sourceParam string, dest *int8) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Int(sourceParam string, dest *int) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustInt(sourceParam string, dest *int) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) intValue(sourceParam string, dest any, bitSize int, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) int(sourceParam string, value string, dest any, bitSize int) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) intsValue(sourceParam string, dest any, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) ints(sourceParam string, values []string, dest any) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Int64s(sourceParam string, dest *[]int64) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustInt64s(sourceParam string, dest *[]int64) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Int32s(sourceParam string, dest *[]int32) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustInt32s(sourceParam string, dest *[]int32) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Int16s(sourceParam string, dest *[]int16) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustInt16s(sourceParam string, dest *[]int16) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Int8s(sourceParam string, dest *[]int8) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustInt8s(sourceParam string, dest *[]int8) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Ints(sourceParam string, dest *[]int) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustInts(sourceParam string, dest *[]int) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Uint64(sourceParam string, dest *uint64) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUint64(sourceParam string, dest *uint64) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Uint32(sourceParam string, dest *uint32) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUint32(sourceParam string, dest *uint32) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Uint16(sourceParam string, dest *uint16) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUint16(sourceParam string, dest *uint16) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Uint8(sourceParam string, dest *uint8) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUint8(sourceParam string, dest *uint8) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Byte(sourceParam string, dest *byte) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustByte(sourceParam string, dest *byte) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Uint(sourceParam string, dest *uint) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUint(sourceParam string, dest *uint) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) uintValue(sourceParam string, dest any, bitSize int, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) uint(sourceParam string, value string, dest any, bitSize int) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) uintsValue(sourceParam string, dest any, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) uints(sourceParam string, values []string, dest any) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Uint64s(sourceParam string, dest *[]uint64) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUint64s(sourceParam string, dest *[]uint64) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Uint32s(sourceParam string, dest *[]uint32) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUint32s(sourceParam string, dest *[]uint32) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Uint16s(sourceParam string, dest *[]uint16) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUint16s(sourceParam string, dest *[]uint16) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Uint8s(sourceParam string, dest *[]uint8) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUint8s(sourceParam string, dest *[]uint8) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Uints(sourceParam string, dest *[]uint) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUints(sourceParam string, dest *[]uint) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Bool(sourceParam string, dest *bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustBool(sourceParam string, dest *bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) boolValue(sourceParam string, dest *bool, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) bool(sourceParam string, value string, dest *bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) boolsValue(sourceParam string, dest *[]bool, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) bools(sourceParam string, values []string, dest *[]bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Bools(sourceParam string, dest *[]bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustBools(sourceParam string, dest *[]bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Float64(sourceParam string, dest *float64) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustFloat64(sourceParam string, dest *float64) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Float32(sourceParam string, dest *float32) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustFloat32(sourceParam string, dest *float32) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) floatValue(sourceParam string, dest any, bitSize int, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) float(sourceParam string, value string, dest any, bitSize int) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) floatsValue(sourceParam string, dest any, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) floats(sourceParam string, values []string, dest any) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Float64s(sourceParam string, dest *[]float64) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustFloat64s(sourceParam string, dest *[]float64) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Float32s(sourceParam string, dest *[]float32) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustFloat32s(sourceParam string, dest *[]float32) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Time(sourceParam string, dest *time.Time, layout string) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustTime(sourceParam string, dest *time.Time, layout string) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) time(sourceParam string, dest *time.Time, layout string, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Times(sourceParam string, dest *[]time.Time, layout string) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustTimes(sourceParam string, dest *[]time.Time, layout string) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) times(sourceParam string, dest *[]time.Time, layout string, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Duration(sourceParam string, dest *time.Duration) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustDuration(sourceParam string, dest *time.Duration) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) duration(sourceParam string, dest *time.Duration, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) Durations(sourceParam string, dest *[]time.Duration) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustDurations(sourceParam string, dest *[]time.Duration) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) durationsValue(sourceParam string, dest *[]time.Duration, valueMustExist bool) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) durations(sourceParam string, values []string, dest *[]time.Duration) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) UnixTime(sourceParam string, dest *time.Time) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUnixTime(sourceParam string, dest *time.Time) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) UnixTimeMilli(sourceParam string, dest *time.Time) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUnixTimeMilli(sourceParam string, dest *time.Time) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) UnixTimeNano(sourceParam string, dest *time.Time) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) MustUnixTimeNano(sourceParam string, dest *time.Time) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}

func (b *ValueBinder) unixTime(sourceParam string, dest *time.Time, valueMustExist bool, precision time.Duration) *ValueBinder {
	_ = "STUB: not implemented"
	return nil
}
