#!/bin/sh

./rebuild.sh
rsync -P -rvzl --delete build/ alex@foosoft.net:/home/alex/www
