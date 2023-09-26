#!/usr/bin/bash
./rebuild.sh
rsync -arv --delete build/ foosoft_foosoft@ssh.nyc1.nearlyfreespeech.net:/home/public
