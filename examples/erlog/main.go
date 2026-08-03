package main

import (
	"github.com/n0rad/go-erlog/logs"
	_ "github.com/n0rad/go-erlog/register" // registers the erlog factory (importing the bare github.com/n0rad/go-erlog package alone does NOT register it)
)

func main() {
	logs.SetLevel(logs.TRACE)

	logs.Trace("I'm trace")
	logs.Debug("I'm debug")
	logs.Info("I'm info")
	logs.Warn("I'm warn")
	logs.Error("I'm error")

	func() {
		defer func() { recover() }()
		func() { logs.Panic("I'm panic") }()
	}()

	logs.Fatal("I'm fatal")
}
