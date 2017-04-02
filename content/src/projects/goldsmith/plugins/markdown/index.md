+++
Area = "projects"
CrumbParent = "goldsmith"
GitHub = "goldsmith-plugins"
Layout = "page"
SubTitle = "Goldsmith"
Tags = ["golang", "goldsmith", "goldsmith-markdown", "goldsmith-plugins", "mit license", "web", "markdown"]
Title = "Goldsmith-Markdown"
+++

The Goldsmith-Markdown plugin generates partial HTML documents from provided Markdown files.

## Usage ##

This plugin operates on [Markdown](https://en.wikipedia.org/wiki/Markdown) files. Unlike modules which provide similar
functionality for other static site generators, Goldsmith-Markdown does not handle front matter. If your input files
include a metadata section, them, they should be first processed by the [Goldsmith-FrontMatter](../frontmatter/) plugin.

Although the names of processed files are preserved, the file extensions are modified to `.html`, reflecting their new
format. The generated markup is intended to be used as input to a templating plugin (such as
[Goldsmith-Layout](../layout)), and as such is not enclosed in `HTML` and `BODY` tags.

The Goldsmith-Markdown plugin can render HTML according to either the [original Markdown
](https://daringfireball.net/projects/markdown/) or the extended [CommonMark](http://commonmark.org/) specifications.
You can specify which renderer to use by constructing the plugin either with the `markdown.NewBasic` and
`markdown.NewCommon` functions respectively.

## License ##

MIT
