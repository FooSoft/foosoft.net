package main

import (
	"flag"
	"html/template"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"go.foosoft.net/goldsmith"
	"go.foosoft.net/goldsmith/devserver"
	"go.foosoft.net/goldsmith/filters/condition"
	"go.foosoft.net/goldsmith/plugins/collection"
	"go.foosoft.net/goldsmith/plugins/frontmatter"
	"go.foosoft.net/goldsmith/plugins/gitrepo"
	"go.foosoft.net/goldsmith/plugins/layout"
	"go.foosoft.net/goldsmith/plugins/livejs"
	"go.foosoft.net/goldsmith/plugins/markdown"
	"go.foosoft.net/goldsmith/plugins/minify"
	"go.foosoft.net/goldsmith/plugins/rule"
	"go.foosoft.net/goldsmith/plugins/syndicate"
)

type builder struct {
	dev bool
}

func (self *builder) Build(contentDir, buildDir, cacheDir string) {
	startTime := time.Now()

	log.Print("building site...")
	defer func() {
		log.Printf("completed in %f sec", time.Since(startTime).Seconds())
	}()

	baseUrl := "https://foosoft.net"

	feedConfig := syndicate.FeedConfig{
		Title:       "FooSoft Productions",
		Url:         baseUrl,
		AuthorName:  "Alex Yatskov",
		AuthorEmail: "alex@foosoft.net",
		RssPath:     "feeds/posts.xml",
		AtomPath:    "feeds/posts.atom",
		JsonPath:    "feeds/posts.json",
		ItemConfig: syndicate.ItemConfig{
			TitleKey:        "Title",
			CreatedKey:      "Date",
			DescriptionKey:  "Description",
			ContentFromFile: true,
		},
	}

	gm := goldmark.New(
		goldmark.WithExtensions(extension.GFM, extension.Typographer),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithUnsafe()),
		goldmark.WithExtensions(highlighting.NewHighlighting(highlighting.WithStyle("github-dark"))),
	)

	collectionComparer := func(i, j *goldsmith.File) bool {
		if iData, iOk := i.Prop("Date"); iOk {
			if jData, jOk := j.Prop("Date"); jOk {
				return iData.(time.Time).UnixNano() > jData.(time.Time).UnixNano()
			}
		}

		if iData, iOk := i.Prop("Title"); iOk {
			if jData, jOk := j.Prop("Title"); jOk {
				return strings.Compare(iData.(string), jData.(string)) < 0
			}
		}

		return strings.Compare(i.Path(), j.Path()) < 0
	}

	gs := goldsmith.Goldsmith{
		CacheDir: cacheDir,
		Clean:    true,
	}

	errs := gs.Begin(contentDir).
		Chain(rule.New()).
		Chain(frontmatter.New()).
		Chain(gitrepo.New(filepath.Dir(contentDir))).
		Chain(markdown.NewWithGoldmark(gm)).
		Chain(syndicate.New(baseUrl, "Feed").WithFeed("posts", feedConfig)).
		Chain(collection.New().Comparer(collectionComparer)).
		Chain(layout.New().Helpers(template.FuncMap{"hasPrefix": strings.HasPrefix})).
		FilterPush(condition.New(self.dev)).Chain(livejs.New()).FilterPop().
		FilterPush(condition.New(!self.dev)).Chain(minify.New()).FilterPop().
		End(buildDir)

	for _, err := range errs {
		log.Print(err)
	}
}

func main() {
	var (
		update = flag.Bool("watch", false, "watch for file changes and update")
		port   = flag.Int("port", 8080, "server port")
	)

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
