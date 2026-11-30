# criterio

A reflection-free Go validation library. Every validator is a `Validator[T] func(T) error`; everything else composes those.

## Commands

- `task test` runs the tests. `task pr` runs tests, format, tidy and lint together.
- `task lint` runs golangci-lint with `--fix`.
- `benchmarks/` is a separate module that needs Go 1.26+. `task bench:readme` regenerates the README chart; run it only on a quiet machine.

## Constraints

- The library supports Go 1.23 (CI tests 1.23 and stable). Do not use language or stdlib features newer than 1.23 outside `benchmarks/`.
- No reflection and no allocations on the success path. Nothing enforces the second one; check `-benchmem` output in `benchmarks/` when touching hot paths.
- Validators with a fixed message return an exported `Err*` value, so callers can match with `errors.Is`. Keep that true through wrappers such as `WithMessage`.
- Field paths use dots for nesting and brackets for elements (`items[0].name`). Map keys are sorted so error output is deterministic.

## Docs

- Doc comments are one line per exported identifier. The package overview in `doc.go` is the exception: `go doc` shows it first, so it carries the usage pattern and the type inference rules.
- Every exported function and type must appear in README.md. `TestReadmeListsExports` fails otherwise.
- A new validator gets a row in its README table and a test. Add an `Example` in `example_test.go` when the call has a non-obvious form, such as an explicit type argument or a type conversion.
