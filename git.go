package main

import (
	"bufio"
	"bytes"
	"path"
	"strings"

	"github.com/FooSoft/goldsmith"
	"github.com/FooSoft/goldsmith-components/filters/wildcard"
)

type git struct {
	gitFiles  []*goldsmith.File
	siteFiles map[string]*goldsmith.File

	repoDbFilter    goldsmith.Filter
	repoFilter      goldsmith.Filter
	repoAllowFilter goldsmith.Filter
}

func (*git) Name() string {
	return "git"
}

func (plugin *git) Initialize(context *goldsmith.Context) error {
	context.Threads(1)

	plugin.siteFiles = make(map[string]*goldsmith.File)
	plugin.repoDbFilter = wildcard.New("**/.git/**")
	plugin.repoFilter = wildcard.New("**/git/**")
	plugin.repoAllowFilter = wildcard.New("**/*.md", "**/*.png")

	return nil
}

func (plugin *git) Process(context *goldsmith.Context, inputFile *goldsmith.File) error {
	if plugin.repoDbFilter.Accept(inputFile) {
		return nil
	}

	if !plugin.repoFilter.Accept(inputFile) {
		plugin.siteFiles[inputFile.Path()] = inputFile
		return nil
	}

	if !plugin.repoAllowFilter.Accept(inputFile) {
		return nil
	}

	if inputFile.Ext() == ".md" {
		var (
			buffer  bytes.Buffer
			scanner = bufio.NewScanner(inputFile)
			first   = true
		)

		for scanner.Scan() {
			line := scanner.Text()

			if first {
				first = false
				if lineTrimmed := strings.TrimSpace(line); strings.HasPrefix(lineTrimmed, "# ") {
					continue
				}
			}

			buffer.Write([]byte(line + "\n"))
		}

		if err := scanner.Err(); err != nil {
			return err
		}

		inputFile = context.CreateFileFromData(inputFile.Path(), buffer.Bytes())
	}

	if inputFile.Name() == "README.md" {
		inputFile.Rename(path.Join(inputFile.Dir(), "index.md"))
	}

	inputFilePath := inputFile.Name()
	for inputFileDir := inputFile.Dir(); inputFileDir != "."; inputFileDir = path.Dir(inputFileDir) {
		if inputFileBase := path.Base(inputFileDir); inputFileBase != "git" {
			inputFilePath = path.Join(inputFileBase, inputFilePath)
		}
	}

	inputFile.Rename(inputFilePath)
	plugin.gitFiles = append(plugin.gitFiles, inputFile)

	return nil
}

func (plugin *git) Finalize(context *goldsmith.Context) error {
	for _, gitFile := range plugin.gitFiles {
		if siteFile, ok := plugin.siteFiles[gitFile.Path()]; ok {
			gitFile.Meta = siteFile.Meta
			plugin.siteFiles[gitFile.Path()] = nil
		}

		context.DispatchFile(gitFile)
	}

	for _, siteFile := range plugin.siteFiles {
		if siteFile != nil {
			context.DispatchFile(siteFile)
		}
	}

	return nil
}
