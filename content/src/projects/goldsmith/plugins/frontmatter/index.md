+++
Area = "projects"
CrumbParent = "goldsmith"
GitHub = "goldsmith-plugins"
Layout = "page"
SubTitle = "Goldsmith"
Tags = ["golang", "goldsmith", "goldsmith-frontmatter", "goldsmith-plugins", "mit license", "web", "markdown", "toml", "yaml", "json"]
Title = "Goldsmith-FrontMatter"
+++

The Goldsmith-FrontMatter plugin extracts the metadata stored in your content. This metadata can include any information
you want, but typically contains the page title, creation date, tags, layout template, and more. It is important to
point out that there are no requirements about what information must be present; this is entirely up to you to decide.

## Usage ##

This plugin accepts Markdown, reStructuredText, and HTML files. File contents are logically divided into *metadata* and
*content* segments, the two being separated by markers indicating which parser to use during processing. It valid to
have content with no metadata; however, if metadata is present, it should begin on the first line of the file.

For [TOML](https://github.com/toml-lang/toml), the metadata is indicated by three plus (`+`) characters as shown below:

```
+++
title = "My homepage"
tags = ["best", "page", "ever"]
+++

Page content goes here.
```

For [JSON](http://json.org/), use the curly brace characters (`{` and `}`) to specify your metadata as follows:

```
{
    "title": "My homepage",
    "tags": ["best", "page", "ever"]
}

Page content goes here.
```

Finally, to use [YAML](http://yaml.org/), you can use three minus (`-`) characters to designate your metadata:

```
---
title: "My homepage"
tags:
  - "best"
  - "page"
  - "ever"

Page content goes here.
```

As mentioned previously, it is important that metadata comes at the beginning of the file. As such, the metadata in the
example below will not be interpreted correctly:

```
This text breaks my metadata!

+++
title = "My homepage"
tags = ["best", "page", "ever"]
+++

Page content goes here.
```

Upon parsing metadata contained in the provided files, the Goldsmith-FrontMatter plugin outputs files with the this
section stripped out. These transformed files are now ready for further processing by plugins such as
[Goldsmith-Markdown](../markdown) or [Goldsmith-Layout](../layout) further down the Goldsmith chain.

## License ##

MIT
