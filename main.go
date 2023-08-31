package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"foosoft.net/projects/goldsmith"
	"foosoft.net/projects/goldsmith-components/devserver"
	"foosoft.net/projects/goldsmith-components/filters/condition"
	"foosoft.net/projects/goldsmith-components/filters/operator"
	"foosoft.net/projects/goldsmith-components/filters/wildcard"
	"foosoft.net/projects/goldsmith-components/plugins/absolute"
	"foosoft.net/projects/goldsmith-components/plugins/collection"
	"foosoft.net/projects/goldsmith-components/plugins/document"
	"foosoft.net/projects/goldsmith-components/plugins/forward"
	"foosoft.net/projects/goldsmith-components/plugins/frontmatter"
	"foosoft.net/projects/goldsmith-components/plugins/index"
	"foosoft.net/projects/goldsmith-components/plugins/layout"
	"foosoft.net/projects/goldsmith-components/plugins/livejs"
	"foosoft.net/projects/goldsmith-components/plugins/markdown"
	"foosoft.net/projects/goldsmith-components/plugins/minify"
	"foosoft.net/projects/goldsmith-components/plugins/rule"
	"foosoft.net/projects/goldsmith-components/plugins/syndicate"
	"foosoft.net/projects/goldsmith-components/plugins/tags"
	"foosoft.net/projects/goldsmith-components/plugins/thumbnail"
	"github.com/PuerkitoBio/goquery"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

type indexRenamer struct{}

func (*indexRenamer) Name() string {
	return "indexRenamer"
}

func (*indexRenamer) Initialize(context *goldsmith.Context) error {
	context.Filter(wildcard.New("**/README.md"))
	return nil
}

func (*indexRenamer) Process(context *goldsmith.Context, inputFile *goldsmith.File) error {
	dir := path.Dir(inputFile.Path())
	inputFile.Rename(path.Join(dir, "index.md"))
	context.DispatchFile(inputFile)
	return nil
}

type titleFixer struct {
	titleExp *regexp.Regexp
}

func (*titleFixer) Name() string {
	return "titleFixer"
}

func (self *titleFixer) Initialize(context *goldsmith.Context) error {
	self.titleExp = regexp.MustCompile(`(?m)^\s*#([^#].*)$`)
	context.Filter(wildcard.New("**/*.md"))
	return nil
}

func (self *titleFixer) Process(context *goldsmith.Context, inputFile *goldsmith.File) error {
	var inputData bytes.Buffer
	if _, err := io.Copy(&inputData, inputFile); err != nil {
		return err
	}

	if titleMatch := self.titleExp.FindSubmatch(inputData.Bytes()); titleMatch != nil {
		fixedData := bytes.NewReader(self.titleExp.ReplaceAll(inputData.Bytes(), nil))
		if fixedFile, err := context.CreateFileFromReader(inputFile.Path(), fixedData); err == nil {
			fixedFile.SetProp("Title", strings.TrimSpace(string(titleMatch[1])))
			fixedFile.CopyProps(inputFile)
			context.DispatchFile(fixedFile)
		} else {
			return err
		}

	} else {
		context.DispatchFile(inputFile)
	}

	return nil
}

type builder struct {
	dev bool
}

func (self *builder) Build(contentDir, buildDir, cacheDir string) {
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
		"projects/argwrap/index.html":         "/projects/vim-argwrap/",
		"projects/kanji-frequency/index.html": "/posts/kanji-frequency/",
		"projects/yomichan-chrome/index.html": "/projects/yomichan/",
		"yomichan/index.html":                 "/projects/yomichan/",
	}

	feedConfig := syndicate.FeedConfig{
		Title:       "FooSoft Productions",
		Url:         "https://foosoft.net",
		AuthorName:  "Alex Yatskov",
		AuthorEmail: "alex@foosoft.net",
		RssPath:     "feeds/posts.xml",
		AtomPath:    "feeds/posts.atom",
		JsonPath:    "feeds/posts.json",
		ItemConfig: syndicate.ItemConfig{
			TitleKey:        "Title",
			CreatedKey:      "Date",
			DescriptionKey:  "Summary",
			ContentFromFile: true,
		},
	}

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

	titleBuilder := func(file *goldsmith.File, doc *goquery.Document) error {
		if _, ok := file.Prop("Title"); !ok {
			file.SetProp("Title", doc.Find("h1").First().Text())
		}

		return nil
	}

	tagBuilder := func(file *goldsmith.File, doc *goquery.Document) error {
		tagStateTemp, ok := file.Prop("TagState")
		if !ok {
			return nil
		}

		tagState, ok := tagStateTemp.(*tags.TagState)
		if !ok || len(tagState.CurrentTags) == 0 {
			return nil
		}

		var builder strings.Builder
		builder.WriteString("<div class=\"tag-list\">")
		for _, tag := range tagState.CurrentTags {
			builder.WriteString(fmt.Sprintf("<a class=\"tag\" href=\"/%s\">%s</a> ", tag.IndexFile.Dir(), tag.RawName))
		}
		builder.WriteString("</div>")

		doc.Find("h1").First().AfterHtml(builder.String())
		return nil
	}

	baseUrl := "https://foosoft.net"
	errs := goldsmith.Begin(contentDir).
		Cache(cacheDir).
		Clean(true).
		Chain(rule.New()).
		Chain(new(indexRenamer)).
		Chain(new(titleFixer)).
		Chain(frontmatter.New()).
		Chain(markdown.NewWithGoldmark(gm)).
		Chain(document.New(titleBuilder)).
		FilterPush(condition.New(!self.dev)).
		Chain(absolute.New().BaseUrl(baseUrl)).
		Chain(minify.New()).
		FilterPop().
		Chain(syndicate.New(baseUrl, "Feed").WithFeed("posts", feedConfig)).
		Chain(collection.New().Comparer(collectionComparer)).
		FilterPush(operator.Not(wildcard.New("**/*.gohtml"))).
		Chain(index.New(indexMeta)).
		FilterPop().
		Chain(tags.New().IndexMeta(tagMeta)).
		Chain(forward.New(forwardMeta).PathMap(forwardPathMap)).
		Chain(layout.New()).
		Chain(document.New(tagBuilder)).
		Chain(thumbnail.New().Style(thumbnail.Crop)).
		FilterPush(condition.New(self.dev)).
		Chain(livejs.New()).
		FilterPop().
		FilterPush(condition.New(!self.dev)).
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
