package middleware

import (
	"github.com/labstack/echo/v5"
)

const (
	extractorLimit = 20
)

type ExtractorSource string

const (
	ExtractorSourceHeader ExtractorSource = "header"

	ExtractorSourceQuery ExtractorSource = "query"

	ExtractorSourcePathParam ExtractorSource = "param"

	ExtractorSourceCookie ExtractorSource = "cookie"

	ExtractorSourceForm ExtractorSource = "form"
)

type ValueExtractorError struct {
	message string
}

func (e *ValueExtractorError) Error() string { _ = "STUB: not implemented"; return "" }

var errHeaderExtractorValueMissing = &ValueExtractorError{message: "missing value in request header"}
var errHeaderExtractorValueInvalid = &ValueExtractorError{message: "invalid value in request header"}
var errQueryExtractorValueMissing = &ValueExtractorError{message: "missing value in the query string"}
var errParamExtractorValueMissing = &ValueExtractorError{message: "missing value in path params"}
var errCookieExtractorValueMissing = &ValueExtractorError{message: "missing value in cookies"}
var errFormExtractorValueMissing = &ValueExtractorError{message: "missing value in the form"}

type ValuesExtractor func(c *echo.Context) ([]string, ExtractorSource, error)

func CreateExtractors(lookups string, limit uint) ([]ValuesExtractor, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func createExtractors(lookups string, limit uint) ([]ValuesExtractor, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func valuesFromHeader(header string, valuePrefix string, limit uint) ValuesExtractor {
	_ = "STUB: not implemented"
	return *new(ValuesExtractor)
}

func valuesFromQuery(param string, limit uint) ValuesExtractor {
	_ = "STUB: not implemented"
	return *new(ValuesExtractor)
}

func valuesFromParam(param string, limit uint) ValuesExtractor {
	_ = "STUB: not implemented"
	return *new(ValuesExtractor)
}

func valuesFromCookie(name string, limit uint) ValuesExtractor {
	_ = "STUB: not implemented"
	return *new(ValuesExtractor)
}

func valuesFromForm(name string, limit uint) ValuesExtractor {
	_ = "STUB: not implemented"
	return *new(ValuesExtractor)
}
