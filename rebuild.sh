#!/bin/bash -e

rm -rf cache
rm -rf build

go run github.com/FooSoft/foosoft.net .
