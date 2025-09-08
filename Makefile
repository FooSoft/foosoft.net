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
	tar -C build -cz . > site.tar.gz
	hut pages publish -d foosoft.net site.tar.gz
	rm site.tar.gz
