#!/bin/sh
./rebuild.sh
rsync --recursive --progress build/ foosoft_foosoft@ssh.phx.nearlyfreespeech.net:/home/public
