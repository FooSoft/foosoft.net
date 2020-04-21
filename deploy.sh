#!/bin/sh
./rebuild.sh
rm -rf ~/projects/foosoft.github.io/*
cp -r build/* ~/projects/foosoft.github.io
pushd ~/projects/foosoft.github.io
git add -A
git commit -m "Update content"
git push
popd
