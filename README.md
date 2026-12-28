# aben-cut

A minimal Go implementation of the Unix `cut` command. It selects and prints specific fields from each line of a delimited text file or stream.

## Features

- Select fields with `-f` (comma, space, or tab separated lists)
- Custom delimiter with `-d` (defaults to tab)
- Reads from a file or from standard input (including `-` for stdin)
- Strips a UTF-8 BOM from the first line
- Prints an empty line for rows that contain none of the requested fields, so output lines match input lines

## Installation

Build the binary from source:

```sh
go build -o aben-cut .
```

Run the test suite:

```sh
go test ./...
```

## Usage

```
aben-cut [-f <list>] [-d <char>] [file]
```

| Option | Description |
| ------ | ----------- |
| `-f <list>` | Fields to select, 1-based. Accepts comma, space, or tab separated lists (e.g. `1,2`, `"1 2"`, `1`). Defaults to `2`. |
| `-d <char>` | Field delimiter. Must be a single character. Defaults to tab. |
| `[file]` | Input file. If omitted or set to `-`, reads from standard input. |

## Examples

Select field 2 (default) from a tab-separated file:

```sh
aben-cut -f2 test/sample.tsv
```

Select multiple fields:

```sh
aben-cut -f1,2 test/sample.tsv
```

Select a field from a comma-separated file:

```sh
aben-cut -f1 -d, test/fourchords.csv
```

Select multiple fields with a space-separated list:

```sh
aben-cut -d, -f"1 2" test/fourchords.csv
```

Read from standard input:

```sh
cat test/sample.tsv | aben-cut -f1
```

Chain with other tools:

```sh
aben-cut -f1 -d, test/fourchords.csv | head -n5
```

## Errors

Invalid field lists or delimiters cause the program to print an error to standard error and exit with code 1.

## Testing

The project includes unit tests for the `cut` and `parseFieldList` functions, as well as end-to-end CLI tests. Run them with:

```sh
go test ./...