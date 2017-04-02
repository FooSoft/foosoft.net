+++
Area = "projects"
CrumbParent = "goldsmith"
GitHub = "goldsmith-plugins"
Layout = "page"
SubTitle = "Goldsmith"
Tags = ["golang", "goldsmith", "goldsmith-abs", "goldsmith-plugins", "mit license", "web"]
Title = "Goldsmith-Abs"
+++

The Goldsmith-Abs plugin converts all relative URLs to absolute paths on your website. This is useful when working with
plugins like [Goldsmith-Layout](../layout/) and [Goldsmith-Collection](../collection/), which can render a page's
content from the context of a different directory (imagine an index page showing inline previews of blog posts). This
plugin makes it easy to fix incorrect relative file references by making sure all paths are absolute before content is
featured on other sections of your site.

## Usage ##

When processing HTML documents, the Goldsmith-Abs plugin assumes that all relative file references are relative to the
server root. For example, a relative reference to `img/food.jpg` from the file `/blog/index.html` will be resolved to
the absolute path `/blog/img/food.jpg`. This is the default plugin behavior and no configuration is needed:

```
errs := goldsmith.Begin(srcDir).
    // ...
    Chain(abs.New()).
    // ...
End(dstDir)
```

If your website is not hosted at the server root, it is possible to specify a custom base path. When the plugin is used
in this manner, the relative image URL featured in the example above will be resolved to `/~account/blog/img/food.jpg`.
The root sever path can be set via the `BaseUrl` method:

```
errs := goldsmith.Begin(srcDir).
    // ...
    Chain(abs.New().BaseUrl("/~account")).
    // ...
End(dstDir)
```

It is also possible to specify custom HTML attributes to search for relative paths (`src` and `href` are the default),
by using the `Attrs` method.

## License ##

MIT
