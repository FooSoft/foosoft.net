#!/bin/sh

./rebuild.sh
rm -rf foosoft.github.io/*
cp -r build/* foosoft.github.io
pushd foosoft.github.io
git add -A
git commit -m "Update content"
git push
popd
