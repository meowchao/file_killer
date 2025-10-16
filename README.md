# File_Killer

simple tool for deleting duplicate using SHA-256 hashing. 

## Installation

clone this repo

```bash
cd file_killer
go build -o fk
```

## Usage

```go
fk -dir <directory> [-dry] [-workers N]
```

## flags 

`-dry`

Dry-run mode — only list duplicates without deleting

`-workers`

Number of concurrent worker goroutines

## Example 

```go
fk -dir /mnt/data -workers 8
```


