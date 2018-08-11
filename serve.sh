#!/bin/sh
go install github.com/FooSoft/webtools/webbuild
$GOPATH/bin/webbuild -watch .
