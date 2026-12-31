# Google App Engine

This example runs Gin on the App Engine standard environment.

The app is a regular Go program that listens on the port given by the `PORT`
environment variable, so you don't need `dev_appserver.py` to run it locally.

## Run locally

```sh
cd app-engine
go run .
```

Then, in another terminal:

```sh
curl http://localhost:8080/ping
# pong
```

Set `PORT` to use a different port:

```sh
PORT=9090 go run .
```

## Deploy

You need a Google Cloud project with App Engine enabled and the
[gcloud CLI](https://cloud.google.com/sdk/docs/install).

```sh
cd app-engine
gcloud app deploy --project YOUR_PROJECT_ID
```

App Engine looks for `go.mod` in this directory and then in its parent
directories, so it uses the one at the root of this repository. In your own
project, keep `app.yaml` and `go.mod` in the same directory.

The `runtime` in `app.yaml` must be a
[supported Go runtime](https://cloud.google.com/appengine/docs/standard/lifecycle/support-schedule#go)
and must not be older than the Go version required by `go.mod`.
