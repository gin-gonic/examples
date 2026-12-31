# Content negotiation

This example picks the response format from the request's `Accept` header,
including a custom media type (`application/problem+json`,
[RFC 9457](https://www.rfc-editor.org/rfc/rfc9457)).

- **Built-in media types**: use `c.Negotiate`.
- **Custom media types**: `c.Negotiate` responds with `406 Not Acceptable`, even
  if you list the type in `Offered`. Use `c.NegotiateFormat` to choose the
  format, set `Content-Type`, and then render with `c.JSON`.

Set `Content-Type` before anything is written. `c.AbortWithStatus` and
`c.AbortWithError` send the headers immediately, so use
`c.AbortWithStatusJSON` instead.

## Run

```sh
go run main.go
```

## Example requests

```sh
# Custom media type
curl -i -H 'Accept: application/problem+json' http://localhost:8080/users/2
# HTTP/1.1 404 Not Found
# Content-Type: application/problem+json
#
# {"title":"Not Found","status":404,"detail":"user 2 does not exist"}

# Built-in media type
curl -i -H 'Accept: application/x-yaml' http://localhost:8080/users/1

# Unsupported media type: 406 Not Acceptable
curl -i -H 'Accept: image/png' http://localhost:8080/users/2
```
