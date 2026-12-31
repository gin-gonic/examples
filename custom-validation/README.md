# Custom validation

This example registers a custom validator (`bookabledate`) and replaces the
default validation errors with messages written for API clients.

- `errors.AsType[validator.ValidationErrors]` gives access to each failed field.
  With Go versions before 1.26, use `errors.As`.
- `errorMessage` maps a validation tag to a message.
- `RegisterTagNameFunc` reports the name used in the request (`check_in`)
  instead of the struct field name (`CheckIn`).

See the [validator docs](https://pkg.go.dev/github.com/go-playground/validator/v10#hdr-Baked_In_Validators_and_Tags)
for all built-in tags, such as `gtfield` and `eqfield`.

## Run

```sh
go run server.go
```

## Example requests

```sh
curl 'http://localhost:8085/bookable?check_in=2118-04-16&check_out=2118-04-17'
# {"message":"Booking dates are valid!"}

curl 'http://localhost:8085/bookable?check_in=2018-03-10'
# {"errors":{"check_in":"must be a future date","check_out":"this field is required"}}

curl 'http://localhost:8085/bookable?check_in=2118-04-17&check_out=2118-04-16'
# {"errors":{"check_out":"must be later than the check-in date"}}
```
