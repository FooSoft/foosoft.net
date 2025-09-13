.PHONY: serve clean build rebuild deploy diff sync

all: build

serve:
	go run . -watch .

clean:
	rm -rf cache
	rm -rf build

build:
	go run . .
	tar -C build -cz . > site.tar.gz

rebuild: clean build

deploy: rebuild
	hut pages publish -d foosoft.net site.tar.gz
	rm site.tar.gz
