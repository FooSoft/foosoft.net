#!/bin/sh
echo building...
./rebuild.sh
echo password:
read -s password
lftp -u alex#yatskov.com,$password -e 'mirror -R -p ./build /alex.yatskov.com/files/www ; quit' ftp.fastmail.com
