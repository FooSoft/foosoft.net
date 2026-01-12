.PHONY: serve clean build rebuild deploy

export ARCHIVE=build.tar.gz

all: build

serve:
	go run . -watch .

clean:
	rm -rf cache
	rm -rf build
	rm -f $(ARCHIVE)

build:
	go run . .
	tar -czf $(ARCHIVE) -C build .

rebuild: clean build

deploy: rebuild
	hut pages publish -d foosoft.net $(ARCHIVE)
