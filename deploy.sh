#!/bin/sh
if [ ! -d foosoft.github.io ]; then
    git clone https://github.com/FooSoft/foosoft.github.io
fi

./rebuild.sh

rm -rf foosoft.github.io/*
cp -r build/* foosoft.github.io

pushd foosoft.github.io
git add -A
git commit -m "Update content"
git push
popd
