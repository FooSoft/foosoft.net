+++
Area = "projects"
CrumbParent = "goldsmith"
GitHub = "goldsmith-plugins"
Layout = "page"
SubTitle = "Goldsmith"
Tags = ["golang", "goldsmith", "goldsmith-breadcrumbs", "goldsmith-plugins", "mit license", "web"]
Title = "Goldsmith-Breadcrumbs"
+++

The Goldsmith-Breadcrumbs plugin builds a content hierarchy which can be used to implement
[breadcrumb](https://en.wikipedia.org/wiki/Breadcrumb_(navigation)) navigation on your site.

## Usage ##

To use this plugin, you must declare the parent-child relationships that exist between your content files. This is
accomplished by setting the `CrumbName` and `CrumbParent` metadata values. Crumb names are optional, but if specified,
have to be unique across your entire web site. Crumb parent definitions specify content ancestry; pieces of content
without parent crumbs are treated as root nodes (it is common to have several roots).

For example, if you have a "projects" page (a child of the "home" page), you could declare the metadata with
[Goldsmith-Frontmatter](../frontmatter/) as follows:

```
+++
CrumbName = "projects"
CrumbParent = "home"
Title = "Projects"
+++
```

Goldsmith-Breadcrumbs will define a `Crumbs` metadata value for each file. This information can be used to render
breadcrumbs with [Bootstrap](http://getbootstrap.com/components/#breadcrumbs) as demonstrated below:

```
<ol class="breadcrumb">
    {{range .Meta.Crumbs.Ancestors}}
    <li><a href="/{{.File.Path}}">{{.File.Meta.Title}}</a></li>
    {{end}}
    <li class="active">{{.Meta.Title}}</li>
</ol>
```

It is possible to set the metadata keys used by this plugin via the `NameKey`, `ParentKey`, and `CrumbKey` methods.

## License ##

MIT
