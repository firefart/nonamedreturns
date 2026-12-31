package main

import "errors"

// allowed: pure documentation, explicit return, no reference
func explicitReturn(a, b int) (sum int) {
	return a + b
}

// reported: report-error-in-defer is true, so defer usage is not exempted
func referencedInDefer() (err error) { // want `named return "err" with type "error" must not be referenced or used by a naked return`
	defer func() {
		err = nil
	}()
	return errors.New("x")
}

// reported: "err" is inspected in defer with report-error-in-defer=true; "sum" stays allowed
func errorInDeferWithUnusedNamedReturn() (sum int, err error) { // want `named return "err" with type "error" must not be referenced or used by a naked return`
	defer func() {
		if err != nil {
			_ = err
		}
	}()
	return 1, errors.New("x")
}
