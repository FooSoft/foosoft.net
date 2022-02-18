#!/usr/bin/bash

./rebuild.sh

work_tree="build/"
git_dir="foosoft.github.io/"
git_args="--work-tree $work_tree --git-dir $git_dir"
git_remote="git@github.com:FooSoft/foosoft.github.io.git"

if [ ! -d $git_dir ]; then
    git clone --bare $git_remote $git_dir
fi

git $git_args difftool -d
