#!/bin/bash -e

./rebuild.sh
rsync -arv --delete foosoft.net:/var/www/foosoft.net/* live/

meld build live
