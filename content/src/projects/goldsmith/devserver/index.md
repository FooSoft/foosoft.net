+++
Area = "projects"
CrumbParent = "goldsmith"
GitHub = "goldsmith-devserver"
Layout = "page"
SubTitle = "Goldsmith"
Tags = ["golang", "goldsmith", "goldsmith-devserver", "mit license", "web"]
Title = "Goldsmith-DevServer"
+++

Goldsmith-DevServer is an HTTP server and a recursive file watcher rolled into one. This minimalist library can be used
with [Goldsmith](/projects/goldsmith/) to automatically regenerate your site when source files change, while allowing
you to view the changes in your web browser.

## Usage ##

The primary goal of Goldsmith-DevServer is to help you get up and running with Goldsmith as quickly as possible. To use
it, simply invoke the exported `devserver.DevServe` function, passing in an object that satisfies the
`devserver.Builder` interface, desired server port number, followed by the source and destination directories.

The library will serve your site, rebuilding it as needed when contents of the source directory (or any descendants) are
modified. It is also possible to pass in additional directories to watch immediately after the destination directory
(not shown). The server will keep running until you manually terminate the process.

Below is a code sample Goldsmith-DevServer usage:

```
package main

import (
	"log"

	"github.com/FooSoft/goldsmith"
	"github.com/FooSoft/goldsmith-devserver"
	"github.com/FooSoft/goldsmith-plugins/frontmatter"
	"github.com/FooSoft/goldsmith-plugins/layout"
	"github.com/FooSoft/goldsmith-plugins/markdown"
)

type builder struct{}

func (b *builder) Build(srcDir, dstDir string) {
	errs := goldsmith.Begin(srcDir).
		Chain(frontmatter.New()).
		Chain(markdown.NewCommon()).
		Chain(layout.New("layoutDir/*.html")).
		End(dstDir)

	for _, err := range errs {
		log.Print(err)
	}
}

func main() {
	devserver.DevServe(new(builder), 8080, "srcDir", "dstDir")
}
```

## License ##

MIT
