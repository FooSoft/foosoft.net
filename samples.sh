#!/usr/bin/bash

pushd ~/projects/goldsmith-samples/bootstrap/
go run main.go --dst=$HOME/projects/foosoft.net/content/src/projects/goldsmith/samples/bootstrap/ --root=/projects/goldsmith/samples/bootstrap/
popd

pushd ~/projects/goldsmith-samples/basic/
go run main.go --dst=$HOME/projects/foosoft.net/content/src/projects/goldsmith/samples/basic/
popd
