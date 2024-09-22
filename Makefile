.PHONY: serve clean build rebuild deploy diff sync

all: build

serve:
	go run . -watch .

clean:
	rm -rf cache
	rm -rf build

build:
	go run . .

rebuild: clean build

deploy: rebuild
	rsync -arv --delete build/ foosoft.net:/var/www/foosoft.net

diff: rebuild
	rsync -arv --delete foosoft.net:/var/www/foosoft.net/* live/
	meld build live

sync:
	git submodule update --remote --merge
