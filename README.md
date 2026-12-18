# argus

Argus is an uptime monitor in progress. Its first endpoint checks that
Argus itself can respond to an HTTP request.

## Run locally

From the repository root, run `go run ./cmd/argus`. Go compiles the
program and starts it. Leave that terminal open and visit
[the health endpoint](http://127.0.0.1:8080/health) in your browser.
You should see `OK`. Press Ctrl+C in the terminal to stop the server.

## How the Go code works

- `go.mod` gives the project its module name and declares the Go version.
- In [main.go](cmd/argus/main.go), `package main` tells Go to build an
  executable. Execution starts in `func main()`.
- `http.HandleFunc` registers the `health` function for `GET /health`.
  Passing `health` without parentheses lets Go call it when a request arrives.
- `http.ListenAndServe` listens on your computer only. The `nil` argument
  selects the default router where we registered the handler.
- `if err := ...; err != nil` stores the returned error in `err` and checks
  it. If the server fails, for example because the port is in use,
  `log.Fatal` prints the error and exits.
- In `health`, `r` points to the incoming request and `w` writes the response.
  `fmt.Fprintln(w, "OK")` sends text to the browser. Go automatically sends
  HTTP status 200 when we write the response without specifying a status.
