// A tiny web server. docker-compose.yaml runs it 3 times as backend-1, backend-2
// and backend-3. Each copy says its own name, so you can see which one answered.
package main // "main" = this is a program you can run (it starts at func main)

import (
	"fmt"      // write text into the reply
	"log"      // print log lines (with a timestamp) to the terminal
	"net/http" // Go's built-in web server
	"os"       // read environment variables
)

func main() {
	// Read the settings that docker-compose.yaml gives each container.
	name := os.Getenv("NAME") // e.g. "backend-1"
	port := os.Getenv("PORT") // e.g. "8080"
	if port == "" {
		port = "8080" // default when PORT is not set
	}

	// GET /health -> "ok". Lets Envoy (or you) check that this backend is alive.
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})

	// Every other path: log the request, then reply with our name.
	// w = the reply we write, r = the request we received.
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s received %s %s", name, r.Method, r.URL.Path)
		fmt.Fprintf(w, "Hello from %s\n", name)
	})

	// Start the server. It keeps running and serving requests until stopped.
	log.Printf("%s is listening on port %s", name, port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
