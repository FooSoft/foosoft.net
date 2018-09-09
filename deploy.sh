#!/bin/sh
./rebuild.sh
source ./password
lftp -u alex#yatskov.com,$PASSWORD -e 'mirror --parallel=3 --reverse --delete --no-perms --no-umask --verbose ./build /alex.yatskov.com/files/www ; quit' https://webdav.fastmail.com
