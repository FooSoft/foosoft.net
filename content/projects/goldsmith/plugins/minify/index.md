+++
Area = "projects"
CrumbParent = "goldsmith"
GitHub = "goldsmith-components"
Layout = "page"
SubTitle = "Goldsmith"
Tags = ["golang", "goldsmith", "goldsmith-minify", "goldsmith-components", "mit license", "web"]
Title = "Goldsmith-Minify"
+++

The Goldsmith-Minify plugin reduces file sizes for several web formats without modifying their behavior in browsers.

## Usage ##

This plugin accepts HTML documents, Cascading Style Sheets, JavaScript files, Scalar Vector Graphics files, and XML
files. Processing produces more terse, but functionally equivalent versions of the input files. As the generated files
are no longer human readable, it is often desirable to skip minification during development. The
[Goldsmith-Condition](../condition) plugin makes it easy to conditionally enable this step for site deploys only.

## License ##

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of
the Software, and to permit persons to whom the Software is furnished to do so,
subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS
FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
