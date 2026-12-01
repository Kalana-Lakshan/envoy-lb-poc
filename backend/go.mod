// go.mod marks this folder as a Go MODULE (a unit the Go tool builds).

// The module's name. It looks like a URL by convention, but nothing is downloaded from it.
module github.com/you/lb-poc/backend

// Minimum Go version. 1.22 is needed for route patterns like "GET /health" in main.go.
// There is no "require" block: the backend uses only Go's standard library.
go 1.22
