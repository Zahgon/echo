package echo

type ProblemError struct {
	Type string `json:"type"`

	Title string `json:"title"`

	Status int `json:"status"`

	Detail string `json:"detail,omitempty"`

	Instance string `json:"instance,omitempty"`
}

func (pe *ProblemError) Error() string { _ = "STUB: not implemented"; return "" }

func (pe *ProblemError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

type ProblemErrorer interface {
	ProblemError() *ProblemError
}

func ProblemDetailsHTTPErrorHandler(exposeError bool) HTTPErrorHandler {
	_ = "STUB: not implemented"
	return *new(HTTPErrorHandler)
}
