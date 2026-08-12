# Design notes

## Scope

temptable walks a Celsius interval and prints the matching Fahrenheit
values. The interval is closed at both ends, so `--from 0 --to 100 --step 10`
yields eleven rows and includes both 0 and 100.

## Conversion

The scale relation is exact:

    F = C * 9/5 + 32

CelsiusToFahrenheit evaluates that expression directly. Multiplication by
1.8 plus 32 keeps every row independent, so one odd input cannot drift the
rest of the table.

## Row construction

Row i is `from + i*step`. The count is `floor((to-from)/step) + 1`, computed
with a small epsilon so binary floating point noise such as
0.30000000000000004 does not drop the final row.

Repeated addition (`c += step`) was rejected: the error grows linearly with
the row count and shows up as a visible one-decimal wobble once the table
passes a few hundred lines.

## Validation

ValidateRange rejects three situations:

1. Non-finite bounds, which cannot be walked.
2. A step at or below zero, which never advances the cursor.
3. `to < from`, which describes an empty interval.

Failures are reported on the writer given to run and exit with code 2,
matching the convention used by the flag package for usage errors.

## Testing

The suites are table driven: each case names a scenario and supplies inputs
plus expected outputs. Conversion tests pin the anchor points (0, 100, 37,
-40); the row builder tests pin counts for exact, partial, and fractional
steps.

## Open items

- Optional Fahrenheit to Celsius direction.
- Optional CSV output for downstream plotting.
