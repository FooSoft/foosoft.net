#!/bin/sh
go install github.com/FooSoft/webtools/webbuild
rm -rf build
$GOPATH/bin/webbuild -watch .
