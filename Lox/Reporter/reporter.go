package reporter

import "log"

type ErrorReporter struct {
	HasError bool
}

func NewErrorReporter() *ErrorReporter {
	return &ErrorReporter{
		HasError: false,
	}
}

// called during stages of compilation to report some errors in code
func (r *ErrorReporter) Error(line uint, message string) {
	r.reportError(line, "", message)
}

// reports the error to the user and
// TODO (optionally) stops compilation
func (r *ErrorReporter) reportError(line uint, where string, message string) {
	log.Printf("[line %v] Error %v: %v", line, where, message)
	r.HasError = true
}
