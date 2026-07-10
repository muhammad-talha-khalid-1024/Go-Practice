// Building an HTTP Server

package main

import (
	"fmt"
	"net/http"
)

// type HelloHandler struct{}

// func (h *HelloHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
// 	w.Write([]byte("Hello!"))
// }

// func main() {
// 	http.Handle("/hello", new(HelloHandler))
// 	if err := http.ListenAndServe(":8080", nil); err != nil {
// 		fmt.Println(err)
// 	}
// }

func main() {
	http.Handle("/hello", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello!"))
	}))
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println(err)
	}
}
