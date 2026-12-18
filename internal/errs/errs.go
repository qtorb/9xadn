package errs

type Kind int

const (
	KindUnexpected Kind = 1
	KindInvalid    Kind = 2
	KindIO         Kind = 3
	KindIncompat   Kind = 4
	KindCancel     Kind = 5
)

type Error struct {
	Kind Kind
	Msg  string
	Err  error
}

func (e *Error) Error() string {
	return e.Msg
}

func (e *Error) Unwrap() error { return e.Err }

func Invalid(m string) *Error           { return &Error{KindInvalid, m, nil} }
func InvalidW(m string, e error) *Error { return &Error{KindInvalid, m, e} }
func IO(m string, e error) *Error       { return &Error{KindIO, m, e} }
func Incompat(m string) *Error          { return &Error{KindIncompat, m, nil} }
func Cancel(m string) *Error            { return &Error{KindCancel, m, nil} }

func ExitCode(e error) int {
	if e == nil {
		return 0
	}
	if x, ok := e.(*Error); ok {
		return int(x.Kind)
	}
	return int(KindUnexpected)
}
