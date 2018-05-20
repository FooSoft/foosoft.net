+++
Area = "projects"
CrumbParent = "goldsmith"
GitHub = "goldsmith-components"
Layout = "page"
SubTitle = "Goldsmith"
Tags = ["golang", "goldsmith", "goldsmith-collection", "goldsmith-components", "mit license", "web"]
Title = "Goldsmith-Collection"
+++

The Goldsmith-Collection plugin allows you to group related content together, making it possible to present it from
other contexts. This can be useful for presenting blog posts on your front page, and displaying summary information
about other types of content on your website. It can be used in conjunction with the
[Goldsmith-Paginate](../goldsmith-paginate) to create large collections which are split across several pages.

## Usage ##

This plugin looks for the `Collection` metadata value on files and aggregates items into a map which is accessible via
the `Groups` key by plugins further down the chain. These metadata keys can be modified via the `CollectionKey` and
`GroupsKey` methods respectively. The files within each group are sorted by filename as the default; it is possible to
provide a custom comparison function via the `Comparer` method.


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
