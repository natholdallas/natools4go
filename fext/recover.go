package fext

import (
	"fmt"
	"runtime/debug"

	"github.com/gofiber/fiber/v3"

	"github.com/natholdallas/natools4go/narder"
)

// Recover converts a handler panic into a returned error.
//
// Register it on a group after the logger: fiber's logger middleware logs the
// access line from the error returned by c.Next(), and a panic that unwinds
// past the logger skips that code, so the request would vanish from the access
// log. With Recover inside the logger the panic becomes an ordinary returned
// error and the line is emitted as for any other failure.
//
//	app.Group("/usr/api/v1").Use(internal.Log("USR"), fext.Recover())
//
// A *Fail panic value is returned unchanged: a rejected request is expected and
// client-facing, so no stack is printed. Any other panic value is logged with
// its stack and returned as an error, which ErrorHandler masks into a 500.
func Recover() fiber.Handler {
	return func(c fiber.Ctx) (err error) {
		defer func() {
			r := recover()
			if r == nil {
				return
			}
			if e, ok := r.(error); ok {
				err = e
			} else {
				err = fmt.Errorf("%v", r)
			}
			if _, ok := r.(*Fail); !ok {
				narder.Errorf("%s %s panic: %v\n%s", c.Method(), c.Path(), r, debug.Stack())
			}
		}()
		return c.Next()
	}
}
