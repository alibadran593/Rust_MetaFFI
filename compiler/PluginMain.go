package main

import (
	compiler "github.com/MetaFFI/plugin-sdk/compiler/go"
)

import "C"

//export init_plugin
func init_plugin() {
	compiler.NewLanguagePluginMain(nil, NewGuestCompiler())
}
func main() {}
