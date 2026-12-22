package go_didactical_apps

// You can edit this code!
// Click here and start typing.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

/*
* Sources:
*	- https://pkg.go.dev/errors
*	- https://go.dev/blog/go1.13-errors
* Errors
* 1. The error interface:
*	- encapsulates only the Error() method which returns a string, that is the message associated with the error.
*	- the predeclared type error is defined as
*		type error interface {
*			Error() string
*		}
*	- it is the conventional interface for representing an error condition, with the nil value representing no error.
*	- in Go it’s idiomatic to communicate errors via an explicit, separate return value. By convention, errors are the last return value and have type error, the above built-in interface.
*	- for instance, a function to read data from a file, using multiple retrun values (the number of read bytes and the error) might be defined as follows:
*		func Read(f *File, b []byte) (n int, err error)
*	- errors can be wrapped to create a logical chain (A wraps B, which wraps C, etc.) that can be queried with functions like errors.Is and errors.AsType.
*	- time simplest way to wrap errors is using fmt.Errorf function, with %w data specifier
*		eg: var ErrPower = errors.New("can't boil water")
*		wrappedErr = fmt.Errorf("Wrapper error for %w", ErrPower)
*	- another idiomatic approach is to use inline errors, in if statements, to take a decision (branch control flow) based on the error
*		eg: if convertedInst, err := e.(timeoutIface); err !=nil {
*			fmt.Println("e implements timeoutIface")
*		}
*
* 2. errors package
*	- defines a series of methods used to manipulate errors
*	- func New(text string) error: method used to construct a new error instance, having the input error message
*	eg: myErr := errors.New("error message")
*	- func As(err error, target any) bool: finds the first error in err's tree that matches target, and if one is found, sets target to that error value and returns true.
*	Otherwise, it returns false. The tree consists of err itself, followed by the errors obtained by repeatedly calling its Unwrap() error or Unwrap() []error method.
*	Determines whether an error or any error in its chain can be assigned to a specific type or interface, allowing access to fields or methods of that type.
*	Focuses on type matching, useful for custom error types or when you need to extract additional information from the error.
*	- func AsType[E error](err error) (E, bool): finds the first error in err's tree that matches the type E, and if one is found, returns that error value and true.
*	Otherwise, it returns the zero value of E and false. An error err matches the type E if the type assertion err.(E) holds or f the error has a method As(target any) bool
*	such that err.As(target) returns true when target is a non-nil *E.
*	- func Is(err, target error) bool: reports whether any error in err's tree matches target error. The target must be comparable. An error is considered to match a target if it
*	is equal to that target or if it implements a method Is(error) bool such that Is(target) returns true. Focuses on value equality, not type. It’s ideal for checking predefined errors.
*	- Use errors.Is when you want to know if a particular error occurred, regardless of how many layers of wrapping exist. Use errors.As when you need to access the underlying error’s
*	type-specific fields or methods, especially for custom error types.
*	-func Join(errs ...error) error: returns an error that wraps the given errors and which implements Unwrap(). Any nil error values are discarded and returns nil if every value in
*	errs is nil. The error formats as the concatenation of the strings obtained by calling the Error method of each element of errs, with a newline between each string.
*	-func Unwrap(err error) error: returns the result of calling the Unwrap method on err, if err's type contains an Unwrap method returning error. Otherwise, Unwrap returns nil.
*	Unwrap only calls a method of the form "Unwrap() error". In particular Unwrap does not unwrap errors returned by Join.
*	- errors.Join does NOT produce a chain using Unwrap() in the same way as %w wrapping. errors.Is and errors.As do traverse into the joined components
*	But manual unwrapping via errors.Unwrap cannot see the joined sub-errors. Thus, manually unwrapping and checking if an error implements a certain interface
*	would fail with joined errors, when one of them implements the interface.
*		eg: errors.Join(errors.New("A"), errors.New("B"), mErr, errors.New("C"))
*		for e := err; e != nil; e = errors.Unwrap(e) {
*			if te, ok := e.(timeoutIface); ok && te.Timeout() {
*				return true
*			}
*		}
*		should be replaced with
*		var te timeoutIface
*		if errors.As(err, &te) && te.Timeout() {
*			return true
*		}
*	-Go’s joined error message contains the plain string of sub-errors, but:
*		-> It does not promote their methods
*		-> It does not expose them through Unwrap()
*		-> It only makes them available to errors.Is and errors.As
*/

import (
	"context"
	"errors"
	"os"
	"strings"
)

// Used to check if the input error implements an interface whch declares a Timeout() method
type timeoutIface interface {
	Timeout() bool
}

// Encapsulate the logic for determining if context's deadline expiration occurred, based on input context and input error
// In Go's networking stack, timeouts can manifest as several errors:
//   - context.Context, at application level => context.DeadlineExceeded
//   - Go low-level I/O wrappers on OS errors for file descriptors => os.ErrDeadlineExceeded
//   - net.package errors, which implement net.Error interface, for socket I/O operations, which can fire before/after the context does => i/o timeout
func IsCtxTimeoutErr(ctx context.Context, err error) bool {
	if ctx == nil || err == nil {
		return false
	}

	// Firstly attempt to detect context deadline exceeded, both as socket level and context level
	if errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, os.ErrDeadlineExceeded) ||
		ctx.Err() == context.DeadlineExceeded {
		return true
	}

	var te timeoutIface
	// If the above condition is bypassed, check if the input error implements an interface declaring a Timeout method, which holds even for net.Error
	if errors.As(err, &te) && te.Timeout() {
		return true
	}

	// In case the input error wraps over other errors, aiming at finding the level when timeout is wrapped
	for e := err; e != nil; e = errors.Unwrap(e) {
		//If the context deadline exceeded error wasn't found in the error tree of err, explicitly search for timeout word in Error()
		if strings.Contains(strings.ToLower(e.Error()), "timeout") {
			return true
		}
	}

	return false
}

func About_Errors() {
	//errors.New(text string) error
	myErr := errors.New("error message")
	fmt.Println(myErr.Error())

	//errors.As(err error, target any)
	if _, err := os.Open("non-existing"); err != nil {
		var pathError *fs.PathError //target string will be set if the PathError is found in err's tree
		if errors.As(err, &pathError) {
			fmt.Println("Failed at path:", pathError.Path)
		} else {
			fmt.Println(err)
		}
	}

	//errors.AsAny[E Error](err error)(E, bool)
	if _, err := os.Open("non-existing"); err != nil {
		if pathError, ok := errors.AsType[*fs.PathError](err); ok {
			fmt.Println("Failed at path:", pathError.Path)
		} else {
			fmt.Println(err)
		}
	}

	//errors.Is(err, target error) bool
	if _, err := os.Open("non-existing"); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			fmt.Println("file does not exist")
		} else {
			fmt.Println(err)
		}
	}

	//errors.Join(err ... error) error
	err1 := errors.New("err1")
	err2 := errors.New("err2")
	err := errors.Join(err1, err2)
	fmt.Println(err)
	if errors.Is(err, err1) {
		fmt.Println("err is err1")
	}
	if errors.Is(err, err2) {
		fmt.Println("err is err2")
	}
	fmt.Println(err.(interface{ Unwrap() []error }).Unwrap())
}

