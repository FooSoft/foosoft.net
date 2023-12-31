#!/bin/bash -e

rm -rf cache
rm -rf build

go run git.foosoft.net/alex/foosoft.net.git .
