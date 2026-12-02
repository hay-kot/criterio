# criterio

A composable validation library for Go. Validators are functions that can be combined, reused, and composed to build complex validation logic.

```bash
go get github.com/hay-kot/criterio
```

Requires Go 1.23+

## Core Concepts

All validators implement a single type:

```go
type Validator[T any] func(val T) error
```

Validators return `nil` on success or an error describing the failure.

Validators with no arguments come in two forms. Some are values you pass as-is, such as `StrEmail` and `Required[string]`. Others are constructors you call to get the validator, such as `Positive[int]()`, `SliceNotEmpty[string]()` and `TimeFuture()`. The tables below show each one with `()` when it is a constructor.

Runnable examples live in [`example_test.go`](example_test.go) and on [pkg.go.dev](https://pkg.go.dev/github.com/hay-kot/criterio).

### Type Inference

`Run` needs every validator to be a `Validator[T]` for the exact type of the value. Go infers `T` from a validator's own arguments, not from the field it ends up checking, so a few cases need help:

```go
// Untyped number literals default to int. Name the type for other numeric fields.
criterio.Run("capacity", e.Capacity, criterio.Between[int64](1, 10000)) // Capacity is int64
criterio.Run("fee", e.Fee, criterio.Min[float64](0))                    // Fee is float64

// Constructors without arguments cannot infer T.
criterio.SliceNotEmpty[Session]()
criterio.MapValues[string](criterio.StrMax(200)) // K given, V inferred

// Named types do not match validators for their underlying type. Convert the value...
criterio.Run("labels", []string(e.Labels), criterio.SliceEach(criterio.StrMax(30))) // type Labels []string
criterio.Run("contact", string(e.Contact), criterio.StrEmail)                       // type Email string

// ...or use a generic validator instantiated with the named type.
criterio.Run("status", e.Status, criterio.OneOf[Status]("draft", "published"))
```

`Positive`, `Negative` and `NonZero` take signed integers and floats only. Use `Min[uint](1)` for unsigned types.

## API Overview

### Running Validators

```go
// Stop on first failure
err := criterio.Run("email", user.Email,
    criterio.Required[string],
    criterio.StrEmail,
)

// Collect all failures
err := criterio.RunAll("email", user.Email,
    criterio.Required[string],
    criterio.StrMin(5),
    criterio.StrEmail,
)
```

### Reusable Validators

```go
validateEmail := criterio.New("email",
    criterio.Required[string],
    criterio.StrEmail,
)

if err := validateEmail(input); err != nil {
    // handle error
}
```

`NewAll` is the same, but collects every failure like `RunAll`.

### Struct Validation

```go
func (u User) Validate() error {
    return criterio.ValidateStruct(
        criterio.Run("name", u.Name,
            criterio.Required[string],
            criterio.StrBetween(2, 100),
        ),
        criterio.Run("email", u.Email,
            criterio.Required[string],
            criterio.StrEmail,
        ),
        criterio.Run("age", u.Age,
            criterio.Min(0),
            criterio.Max(150),
        ),
        criterio.Struct("address", u.Address),
    )
}
```

### Nested Structs

Types with a `Validate() error` method (`criterio.Validatable`) nest without reflection:

```go
func (in RecipeIn) Validate() error {
    return criterio.ValidateStruct(
        criterio.Struct("nutrition", in.Nutrition),          // nutrition.protein: ...
        criterio.StructPtr("scalePresets", in.ScalePresets), // nil passes
        criterio.Structs("ingredients", in.Ingredients),     // ingredients[1].name: ...
        criterio.StructMap("mealTypes", in.MealTypes),       // mealTypes[dinner].name: ...
    )
}
```

`StructPtr` works with value and pointer receivers. Pair it with `Run(field, p, criterio.Required[*T])` when the pointer is required. `Structs` and `StructMap` accept named slice and map types, report every failing element, and order map keys like `ValidateMap`. `Nest(field, err)` remains for errors that do not come from a `Validate` method.

### Conditional Validation

```go
// Only validate if condition is true
criterio.When(u.IsPremium, criterio.Required[string])

// Skip validation if condition is true
criterio.SkipIf(u.IsGuest, criterio.StrEmail)
```

### Optional Values

```go
// Pointer fields: nil passes, otherwise the value is checked
criterio.Run("nickname", u.Nickname, criterio.Optional(criterio.StrBetween(2, 30)))

// Required pointer: reject nil first
criterio.Run("timezone", u.Timezone,
    criterio.Required[*string],
    criterio.Optional(criterio.StrTimezone),
)

// Value fields: the zero value passes, otherwise the value is checked
criterio.Run("website", u.Website, criterio.OmitZero(criterio.StrHTTPURL))
```

### Custom Messages

```go
criterio.Run("ageRange", in.AgeRange,
    criterio.WithMessage(criterio.StrMatches(ageRangeRe), "must be an age range such as 19-30 or 51+"),
)

// Equal prints the expected value, so hide it for secrets
criterio.Run("passwordConfirm", in.PasswordConfirm,
    criterio.WithMessage(criterio.Equal(in.Password), "must match password"),
)
```

The original error stays reachable with `errors.Is` and `errors.As`.

### Slice Validation

```go
func (u User) Validate() error {
    return criterio.ValidateStruct(
        criterio.Run("name", u.Name, criterio.Required[string]),
        criterio.ValidateSlice("addresses", u.Addresses, Address.Validate),
    )
}
// Error: "addresses[0].street: is required"
```

For simple slices:

```go
criterio.ValidateSlice("emails", emails, criterio.StrEmail)
// Error: "emails[1]: must be a valid email address"
```

`SliceEach`, `MapKeys` and `MapValues` work as validators inside `Run`. They check every element and report each failure at its own path, with map keys in sorted order:

```go
criterio.Run("tags", tags, criterio.SliceLenMax[string](20), criterio.SliceEach(criterio.StrMax(50)))
// Error: "tags[3]: must be no more than 50 characters"

criterio.Run("scales", scales, criterio.MapValues[uuid.UUID](criterio.Positive[float64]()))
// Error: "scales[0b8e...]: must be positive"
```

### Map Validation

```go
criterio.ValidateMap("mealTypes", settings.MealTypes, MealTypeConfig.Validate)
// Error: "mealTypes[dinner].name: is required"
```

Errors are sorted by key, so the output does not depend on map iteration order.

### Combinators

```go
// Pass if any validator passes
criterio.Or(criterio.StrEmail, criterio.StrNumeric)

// Invert a validator
criterio.Not(criterio.StrNumeric, "cannot be all numbers")
```

## Available Validators

### General

| Validator                      | Description             |
| ------------------------------ | ----------------------- |
| `Required[T comparable]`       | Value is non-zero       |
| `OneOf[T comparable](vals...)` | Value is in allowed set |
| `Equal(want)`                  | Value equals want       |
| `Valid[T]`                     | `T.IsValid()` is true   |
| `Optional(vs...)`              | Nil pointer passes, otherwise runs vs on the value |
| `OmitZero(vs...)`              | Zero value passes, otherwise runs vs |
| `WithMessage(v, msg)`          | Replaces v's error message |

### Numeric (ordered types)

| Validator            | Description                |
| -------------------- | -------------------------- |
| `Min(n)`             | Value >= n                 |
| `Max(n)`             | Value <= n                 |
| `Between(low, high)` | Value in range [low, high] |
| `GreaterThan(n)`     | Value > n                  |
| `LessThan(n)`        | Value < n                  |
| `Positive[T]()`      | Value > 0                  |
| `Negative[T]()`      | Value < 0                  |
| `NonZero[T]()`       | Value != 0                 |
| `MultipleOf(n)`      | Value divisible by n       |

`Positive`, `Negative` and `NonZero` use the `SignedNumber` constraint, and `MultipleOf` uses `Integer`. The rest accept any `cmp.Ordered` type.

### Strings

| Validator               | Description                         |
| ----------------------- | ----------------------------------- |
| `StrNotEmpty`           | Non-empty after trimming whitespace |
| `StrMin(n)`             | At least n characters               |
| `StrMax(n)`             | At most n characters                |
| `StrBetween(low, high)` | Length in range [low, high]         |
| `StrMatches(re)`        | Matches regex pattern               |
| `StrEmail`              | Valid email format                  |
| `StrURL`                | Valid URL with scheme and host      |
| `StrHTTPURL`            | Valid http or https URL with host   |
| `StrHexColor`           | `#` plus 3, 4, 6 or 8 hex digits    |
| `StrTimeFormat(layout)` | Parses with `time.Parse(layout)`    |
| `StrTimezone`           | IANA time zone name                 |
| `StrUUID`               | Valid UUID format                   |
| `StrAlpha`              | Letters only                        |
| `StrAlphanumeric`       | Letters and numbers only            |
| `StrNumeric`            | Digits only                         |
| `StrContains(s)`        | Contains substring                  |
| `StrHasPrefix(s)`       | Starts with prefix                  |
| `StrHasSuffix(s)`       | Ends with suffix                    |
| `StrNoWhitespace`       | No whitespace characters            |
| `StrLowercase`          | All lowercase                       |
| `StrUppercase`          | All uppercase                       |
| `StrOneOf(vals...)`     | Value is in allowed set             |

### Slices

| Validator                    | Description                     |
| ---------------------------- | ------------------------------- |
| `SliceNotEmpty[T]()`         | At least one element            |
| `SliceLenMin(n)`             | At least n elements             |
| `SliceLenMax(n)`             | At most n elements              |
| `SliceLenBetween(low, high)` | Length in range [low, high]     |
| `SliceUnique[T]()`           | All elements are unique         |
| `SliceEach(v)`               | Apply validator to each element |

### Maps

| Validator                  | Description                      |
| -------------------------- | -------------------------------- |
| `MapNotEmpty[K, V]()`      | At least one entry               |
| `MapLenMin(n)`             | At least n entries               |
| `MapLenMax(n)`             | At most n entries                |
| `MapLenBetween(low, high)` | Entry count in range [low, high] |
| `MapKeys(v)`               | Apply validator to all keys      |
| `MapValues(v)`             | Apply validator to all values    |

### Network

| Validator    | Description                 |
| ------------ | --------------------------- |
| `NetIP`      | Valid IPv4 or IPv6 address  |
| `NetIPv4`    | Valid IPv4 address          |
| `NetIPv6`    | Valid IPv6 address          |
| `NetCIDR`    | Valid CIDR notation         |
| `NetHost`    | Valid hostname              |
| `NetPort`    | Valid port number (1-65535) |
| `NetPortStr` | Valid port number as string |

### Time

| Validator                 | Description                |
| ------------------------- | -------------------------- |
| `TimeFuture()`            | Time is in the future      |
| `TimePast()`              | Time is in the past        |
| `TimeAfter(t)`            | Time is after t            |
| `TimeBefore(t)`           | Time is before t           |
| `TimeBetween(start, end)` | Time in range [start, end] |

### Duration

| Validator               | Description                   |
| ----------------------- | ----------------------------- |
| `DurPositive`           | Duration > 0                  |
| `DurMin(d)`             | Duration >= d                 |
| `DurMax(d)`             | Duration <= d                 |
| `DurBetween(low, high)` | Duration in range [low, high] |

## Error Handling

Errors are returned as `FieldErrors`, a slice of `FieldError`:

```go
type FieldError struct {
    Field string
    Err   error
}
```

### Error Output

Single field error:

```
email: must be a valid email address
```

Multiple errors (from `RunAll` or `ValidateStruct`):

```
validation failed: name: must be between 2 and 100 characters; email: must be a valid email address
```

Nested struct errors use dot notation:

```
address.street: is required
address.zip: must contain only digits
```

Slice errors use bracket notation:

```
addresses[0].street: is required
emails[1]: must be a valid email address
```

### Matching Errors

Validators with a fixed message return exported errors such as `criterio.ErrRequired` and `criterio.ErrStrEmail`. They stay matchable through `FieldError`, `FieldErrors` and `WithMessage`:

```go
if errors.Is(err, criterio.ErrRequired) {
    // ...
}
```

### Accessing Individual Errors

```go
if err := user.Validate(); err != nil {
    var fieldErrs criterio.FieldErrors
    if errors.As(err, &fieldErrs) {
        for _, fe := range fieldErrs {
            fmt.Printf("%s: %s\n", fe.Field, fe.Err.Error())
        }
    }
}
```

### Building Errors by Hand

For checks that span several fields, build the same error types yourself. `ValidateStruct` and `Nest` flatten them like any other field error.

```go
var errs criterio.FieldErrorsBuilder
if in.Start.After(in.End) {
    errs = errs.Append("end", errors.New("must be after start"))
}
return errs.ToError() // nil when nothing was appended
```

`NewFieldError(field, err)` and `NewFieldErrors(field, err)` wrap a single error.

## Customization

`StrEmail` accepts a dot-atom local part and a host of two or more labels, with UTF-8 letters in both. Set `EmailRegex` to use a pattern instead.

The other string validators use exported regex patterns that can be modified globally:

```go
var (
    EmailRegex        *regexp.Regexp // nil: StrEmail uses its built-in check
    UUIDRegex         *regexp.Regexp
    AlphaRegex        *regexp.Regexp
    AlphanumericRegex *regexp.Regexp
    NumericRegex      *regexp.Regexp
    WhitespaceRegex   *regexp.Regexp
    HexColorRegex     *regexp.Regexp
)
```

Override in an init function to change validation behavior:

```go
func init() {
    criterio.EmailRegex = regexp.MustCompile(`your-pattern`)
}
```

## Benchmarks

Comparison against manual validation and [go-playground/validator](https://github.com/go-playground/validator).

Run `task bench:readme` to regenerate. The benchmarks are a separate module and need Go 1.26+, because the current go-playground/validator does. The library itself still needs only Go 1.23.

**Key takeaways:**

- No allocations on valid input in any scenario.
- 2-4x faster than go-playground/validator on valid input. The gap is smaller on invalid input, because criterio collects every failure with its field path.
- Close to hand-written checks on valid input. Hand-written code is much faster on invalid input because it returns the first error without a field path.

<!-- BENCHMARK_START -->

Measured with go1.27.4 on Apple M5 Pro, median of 6 runs.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/benchmarks-dark.svg">
    <img src="docs/benchmarks-light.svg" alt="Time per operation for criterio, go-playground/validator and manual validation">
  </picture>
</p>

Time per operation (lower is better):

| Scenario | criterio | validator | manual | criterio vs validator |
|---|---:|---:|---:|---:|
| Email, valid | **170 ns** | 411 ns | 163 ns | 2.4x faster |
| Email, invalid | **279 ns** | 414 ns | 163 ns | 1.5x faster |
| User, valid | **186 ns** | 620 ns | 105 ns | 3.3x faster |
| User, invalid | **372 ns** | 456 ns | 7.1 ns | 1.2x faster |
| Order, valid | **386 ns** | 1.17 µs | 264 ns | 3.0x faster |
| Order, invalid | **988 ns** | 992 ns | 9.2 ns | 1.0x faster |
| Slice, valid | **16.2 ns** | 288 ns | 1.7 ns | 17.8x faster |
| User, parallel | **53.7 ns** | 213 ns | 55.0 ns | 4.0x faster |

Memory per operation, as bytes / allocations:

| Scenario | criterio | validator | manual |
|---|---:|---:|---:|
| Email, valid | **0 B / 0** | 88 B / 5 | 0 B / 0 |
| Email, invalid | **56 B / 2** | 328 B / 12 | 16 B / 1 |
| User, valid | **0 B / 0** | 137 B / 6 | 88 B / 5 |
| User, invalid | **398 B / 13** | 800 B / 20 | 16 B / 1 |
| Order, valid | **0 B / 0** | 374 B / 13 | 88 B / 5 |
| Order, invalid | **2225 B / 42** | 2298 B / 34 | 16 B / 1 |
| Slice, valid | **0 B / 0** | 184 B / 12 | 0 B / 0 |
| User, parallel | **0 B / 0** | 148 B / 6 | 88 B / 5 |

<!-- BENCHMARK_END -->

## License

MIT
