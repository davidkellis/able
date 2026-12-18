package runtime

import "sync"

// ErrorDetails resolves a raised value's message and cause on first use.
// A user error's message() and cause() are user code: each runs when the
// failure is reported or the error is asked for it, not when it is raised
// (a raise that is rescued never calls them).
type ErrorDetails struct {
	messageOnce sync.Once
	causeOnce   sync.Once
	messageFn   func() string
	causeFn     func() Value
	message     string
	cause       Value
}

// NewErrorDetails returns details computed on first use by message and cause.
func NewErrorDetails(message func() string, cause func() Value) *ErrorDetails {
	return &ErrorDetails{messageFn: message, causeFn: cause}
}

func (d *ErrorDetails) text() string {
	d.messageOnce.Do(func() {
		if d.messageFn != nil {
			d.message = d.messageFn()
			d.messageFn = nil
		}
	})
	return d.message
}

func (d *ErrorDetails) causeValue() Value {
	d.causeOnce.Do(func() {
		if d.causeFn != nil {
			d.cause = d.causeFn()
			d.causeFn = nil
		}
	})
	return d.cause
}

// Text is the error's message, resolving deferred details.
func (v ErrorValue) Text() string {
	if v.Details != nil {
		return v.Details.text()
	}
	return v.Message
}

// CauseValue is the error's cause, resolving deferred details.
func (v ErrorValue) CauseValue() (Value, bool) {
	if v.Details != nil {
		cause := v.Details.causeValue()
		return cause, cause != nil
	}
	if v.Payload == nil {
		return nil, false
	}
	cause, ok := v.Payload["cause"]
	return cause, ok && cause != nil
}
