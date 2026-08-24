# temptable-cli

Print a Celsius to Fahrenheit table with a configurable step. The CLI checks
the range before printing, so a zero step or an inverted interval fails with
exit code 2 instead of an empty table.

```
go run . --from 0 --to 100 --step 10
```

Rows are computed as `from + i*step` rather than by repeated addition, so
long tables stay close to the arithmetic ideal. Tests are table driven:

```
go test ./...
```
