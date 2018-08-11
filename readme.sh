#!/bin/sh
go install github.com/FooSoft/webtools/web2readme
$GOPATH/bin/web2readme ~/projects/foosoft.net ~/projects
