+++
Area = "projects"
CrumbParent = "goldsmith"
GitHub = "goldsmith-plugins"
Layout = "page"
SubTitle = "Goldsmith"
Tags = ["golang", "goldsmith", "goldsmith-minify", "goldsmith-plugins", "mit license", "web"]
Title = "Goldsmith-Minify"
+++

The Goldsmith-Minify plugin reduces file sizes for several web formats without modifying their behavior in browsers.

## Usage ##

This plugin accepts HTML documents, Cascading Style Sheets, JavaScript files, Scalar Vector Graphics files, and XML
files. Processing produces more terse, but functionally equivalent versions of the input files. As the generated files
are no longer human readable, it is often desirable to skip minification during development. The
[Goldsmith-Condition](../condition) plugin makes it easy to conditionally enable this step for site deploys only.

## License ##

MIT
