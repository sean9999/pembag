# PEM bag

PEM Bag is a package for manipulating PEM data.

It is library-first, but provides some CLIs which act as proof-of-concept and can be useful in real-life too.

```bash
go test ./...           # run all tests
go test -run TestName   # run a single test
go build ./cmd/pembag   # build the CLI binary
go run ./cmd/pembag [TYPE] <file.pem>  # run CLI directly
```

