# Testing

Run these commands from the repo root.

Run all tests:

```sh
go test ./...
```

Show each test name and its result:

```sh
go test -v
```

Run one test, for example `TestComputeStats`:

```sh
go test -run TestComputeStats -v
```

## Tests in `main_test.go`

- `TestBuildQuery`
- `TestComputeStats`
- `TestScoreAndGrade`
