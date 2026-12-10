// HTTP/1.1 server matched to main.able: GET /hello returns a 13-byte text
// body from net/http on 127.0.0.1:18080 until killed.
package main

import (
	"fmt"
	"net"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("Hello, World!"))
	})
	listener, err := net.Listen("tcp", "127.0.0.1:18080")
	if err != nil {
		panic(err)
	}
	fmt.Println("listening")
	panic(http.Serve(listener, mux))
}
