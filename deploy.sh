#!/bin/sh
echo building...
./rebuild.sh
echo password:
read -s password
lftp -u alex#yatskov.com,$password -e 'mirror --parallel=3 --reverse --delete --no-perms --no-umask --verbose ./build /alex.yatskov.com/files/www ; quit' https://webdav.fastmail.com
