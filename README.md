# patch-sorter

CLI tool to organize and group code patches based on file changes and authors.

## Features

- Group patches by author or file
- Filter patches by keywords or commit message
- Export sorted patch lists for collaboration

## Installation

```sh
go build -o patch-sorter .
```

## Usage

```sh
patch-sorter [options] <patch-files>
```

### Grouping

Group patches by author:

```sh
patch-sorter --group=author patches/*.patch
```

Group patches by file:

```sh
patch-sorter --group=file patches/*.patch
```

### Filtering

Filter patches containing "bugfix":

```sh
patch-sorter --filter=bugfix patches/*.patch
```

### Exporting

Export grouped patch list to CSV:

```sh
patch-sorter --group=author --export=grouped.csv patches/*.patch
```

## CLI Options

- `--group=author|file`: Group patches by author or touched files.
- `--filter=<keyword>`: Filter patches by keyword in commit message.
- `--export=<filename>`: Export sorted/grouped patch list to the given file.
- `--help`: Show help message.

## Contributing

Feel free to open issues or PRs if you discover problems or have new feature ideas.
