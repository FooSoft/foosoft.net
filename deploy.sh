#!/bin/sh
./rebuild.sh
rsync --recursive --progress --delete build/ foosoft_foosoft@ssh.phx.nearlyfreespeech.net:/home/public
