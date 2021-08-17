package main

import (
	"flag"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/FooSoft/goldsmith"
	"github.com/FooSoft/goldsmith-components/devserver"
	"github.com/FooSoft/goldsmith-components/filters/condition"
	"github.com/FooSoft/goldsmith-components/filters/operator"
	"github.com/FooSoft/goldsmith-components/filters/wildcard"
	"github.com/FooSoft/goldsmith-components/plugins/collection"
	"github.com/FooSoft/goldsmith-components/plugins/forward"
	"github.com/FooSoft/goldsmith-components/plugins/frontmatter"
	"github.com/FooSoft/goldsmith-components/plugins/index"
	"github.com/FooSoft/goldsmith-components/plugins/layout"
	"github.com/FooSoft/goldsmith-components/plugins/livejs"
	"github.com/FooSoft/goldsmith-components/plugins/markdown"
	"github.com/FooSoft/goldsmith-components/plugins/minify"
	"github.com/FooSoft/goldsmith-components/plugins/tags"
	"github.com/FooSoft/goldsmith-components/plugins/thumbnail"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

type builder struct {
	dev bool
}

func (b *builder) Build(contentDir, buildDir, cacheDir string) {
	startTime := time.Now()
	log.Print("building site...")

	gm := goldmark.New(
		goldmark.WithExtensions(extension.GFM, extension.Typographer),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithUnsafe()),
		goldmark.WithExtensions(highlighting.NewHighlighting(highlighting.WithStyle("solarized-dark"))),
	)

	tagMeta := map[string]interface{}{
		"Area":   "tags",
		"Layout": "tag",
	}

	indexMeta := map[string]interface{}{
		"Layout": "index",
	}

	forwardMeta := map[string]interface{}{
		"Layout": "forward",
		"Title":  "File Moved",
	}

	forwardPathMap := map[string]string{
		"mangle/index.html":                   "/projects/mangle/",
		"projects/kanji-frequency/index.html": "/posts/kanji-frequency/",
		"projects/yomichan-chrome/index.html": "/projects/yomichan/",
		"yomichan/index.html":                 "/projects/yomichan/",
	}

	collectionComparer := func(i, j *goldsmith.File) bool {
		if iData, iOk := i.Meta["Date"]; iOk {
			if jData, jOk := j.Meta["Date"]; jOk {
				return iData.(time.Time).UnixNano() > jData.(time.Time).UnixNano()
			}
		}

		if iData, iOk := i.Meta["Title"]; iOk {
			if jData, jOk := j.Meta["Title"]; jOk {
				return strings.Compare(iData.(string), jData.(string)) < 0
			}
		}

		return strings.Compare(i.Path(), j.Path()) < 0
	}

	errs := goldsmith.Begin(contentDir).
		Cache(cacheDir).
		Clean(true).
		Chain(frontmatter.New()).
		Chain(new(git)).
		Chain(markdown.NewWithGoldmark(gm)).
		Chain(collection.New().Comparer(collectionComparer)).
		FilterPush(operator.Not(wildcard.New("**/*.gohtml"))).
		Chain(index.New(indexMeta)).
		FilterPop().
		Chain(tags.New().IndexMeta(tagMeta)).
		Chain(forward.New(forwardMeta).PathMap(forwardPathMap)).
		Chain(layout.New()).
		Chain(thumbnail.New()).
		FilterPush(condition.New(b.dev)).
		Chain(livejs.New()).
		FilterPop().
		FilterPush(condition.New(!b.dev)).
		Chain(minify.New()).
		FilterPop().
		End(buildDir)

	for _, err := range errs {
		log.Print(err)
	}

	log.Printf("completed in %f sec", time.Since(startTime).Seconds())
}

func main() {
	update := flag.Bool("watch", false, "watch for file changes and update")
	port := flag.Int("port", 8080, "server port")
	flag.Parse()

	if flag.NArg() != 1 {
		log.Fatal("unexpected number of arguments")
	}

	var (
		baseDir    = flag.Arg(0)
		contentDir = filepath.Join(baseDir, "content")
		buildDir   = filepath.Join(baseDir, "build")
		cacheDir   = filepath.Join(baseDir, "cache")
	)

	b := &builder{*update}
	if *update {
		devserver.DevServe(b, *port, contentDir, buildDir, cacheDir)
	} else {
		b.Build(contentDir, buildDir, cacheDir)
	}
}
