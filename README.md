Indexing Data Example -

```json
"exchangecode": 5,
"symunqname": "BANKEX 25-Feb-2027 CE 64000",
"scripcode": 843172,
"symname": "BANKEX",
"instrumenttype": "OPTIDX",
```

## How to use

- Create a `master.json` file with the above format and run `go run .`
- Check the query params from http handler
- Full indexed data including all exchanges shouldn't consume more than ~70 MB in memory
