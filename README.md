# FileTug – modern CLI file browser/picker with neat UI

![Fast](https://img.shields.io/badge/Fast-Go-blue)
[![Open Source](https://img.shields.io/badge/Open%20Source-GPLv3-brightgreen)](LICENSE)
![Cross Platform](https://img.shields.io/badge/Corss%20platform-Mac%20%7C%20Linux%20%7C%20Windows-black)

- Developed using [Go](https://go.dev/) programming language
- Free to use & open source - [GPLv3 License](LICENSE)
    - You can support development of FileTug by [sponsoring it on GitHub](https://github.com/sponsors/filetug) or
      by [becoming a patron](https://www.patreon.com/cw/filetug) at Patreon.

<!-- dev-approach:v1 -->
## Our approach to development

We build with our own tooling:

- **[SpecScore](https://specscore.org)** — specify requirements as `SpecScore.md` artifacts
- **[SpecStudio](https://specscore.studio)** — author & manage specs across their lifecycle
- **[inGitDB](https://ingitdb.com)** — store structured data in Git where applicable
- **[DALgo](https://dalgo.io)** — data access layer for Go
- **[cover100.dev](https://cover100.dev)** — drive toward 100% test coverage
- **[DataTug](https://datatug.io)** — query & explore data
<!-- /dev-approach -->

## ♺ Continuous Integration — [![Build and Test](https://github.com/filetug/filetug/actions/workflows/build.yml/badge.svg)](https://github.com/filetug/filetug/actions/workflows/build.yml) [![Go Report Card](https://goreportcard.com/badge/github.com/filetug/filetug?cache=0)](https://goreportcard.com/report/github.com/filetug/filetug) [![Coverage Status](https://coveralls.io/repos/github/filetug/filetug/badge.svg?branch=main&cache=7)](https://coveralls.io/github/filetug/filetug?branch=main) [![GoDoc](https://godoc.org/github.com/filetug/filetug?status.svg)](https://godoc.org/github.com/filetug/filetug)

We currently have **100% test coverage**!

While this is a strong baseline, there is always room to improve test quality and depth.
We are committed to maintaining and strengthening our test suite to ensure FileTug remains reliable and stable.
Pull requests that improve tests are very welcome and will be very much appreciated.

## Why FileTug and not MC/ranger/etc.?

> Other file managers show what files exist. Users want to know what those files are.

### Key Differentiators

<table>
    <tr>
        <td width="25%">
            <img alt="FileTug avatar" src="https://github.com/filetug/filetug/blob/main/docs/filetug-avatar1.png?raw=true" />
        </td>
        <td>
            <ul>
                <li>
                    It is fast!
                    <ul>
                        <li>Non-blocking progressive UI (<i>that pulls data in the background</i>).</li>
                        <li>Predictive pre-fetching (<i>to be implemented)</i></li>
                        <li>Caching of data for network resources (<i>with in-background refresh - to be implemented</i>)
                    </ul>
                </li>
                <li>Smart summarizer that provides a concise overview of directory contents</li>
                <li>Smart previewers showing summary and key info for a file</li>
                <li>Quick selection of files and directories by mask with a collection of named patterns</li>
                <li>Quick navigation to favorite, frequently used, and recent directories</li>
                <li>Build-in git client that provides git status and allows to stage/commit/rollback/etc.</li>
                <li>Log viewer with milestones</li>
            </ul>
        </td>
    </tr>
</table>

## Installation

![Cross Platform](https://img.shields.io/badge/Corss%20platform-Mac%20%7C%20Linux%20%7C%20Windows-black)

### Mac OS

```shell
brew tap filetug/filetug
brew install filetug
ft
```

### Linux

_To be implemented._

### Windows

_To be implemented._

### From source:

```shell
go install github.com/filetug/filetug@main
ln -s "$(go env GOPATH)/bin/filetug" "$(go env GOPATH)/bin/ft"
ft
```

## Usage

To start in the current directory:

```shell
ft
```

To start at the specific directory or file:

```shell
ft <PATH_TO_DIRECTORY_OR_FILE>
```

## Libraries used

- [Bubble Tea](https://charm.land/bubbletea) and [tuigoff](https://github.com/tuigoff/tuigoff) - the terminal UI: Elm architecture, the shared navigation shell, lists, trees, grids and forms
- [chroma](https://github.com/alecthomas/chroma) - Go syntax highlighting library

## Contributing

Contributions are welcome!

Please read the [CONTRIBUTING.md](docs/CONTRIBUTING.md) for details on how to contribute to this project.

All contributors and AI agents should follow [our guidelines](docs/GUIDELINES.md).
