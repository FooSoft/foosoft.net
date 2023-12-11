#!/bin/bash -e

./rebuild.sh
rsync -arv --delete build/ foosoft.net:/var/www/foosoft.net
