# patch-sorter

patch-sorter is a CLI tool to organize and group code patches based on file changes and authors. It helps reviewers sort and filter patch files by contributor, affected files, or commit message for easier collaboration.

## Installation

Requires Go 1.18 or later.

```sh
git clone https://github.com/youruser/patch-sorter.git
cd patch-sorter
go mod tidy
```

## Usage

Group patches by author:
```sh
go run main.go group --by=author --patches=patches/
```

Group patches by affected file:
```sh
go run main.go group --by=file --patches=patches/
```

Filter patches by keywords in commit message:
```sh
go run main.go filter --keyword="bugfix" --patches=patches/
```

Export sorted patch list:
```sh
go run main.go export --format=json --output=patch-list.json --patches=patches/
```
