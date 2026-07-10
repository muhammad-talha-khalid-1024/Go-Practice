// Request Routing with ServeMux

package main

import (
	"fmt"
	"net/http"
)

func main() {
	router := http.NewServeMux()

	router.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	})

	router.HandleFunc("POST /hello/{userId}", func(w http.ResponseWriter, r *http.Request) {
		userId := r.PathValue("userId")

		w.Write([]byte(fmt.Sprintf("Hello %s", userId)))
	})

	if err := http.ListenAndServe(":8080", router); err != nil {
		fmt.Println(err)
	}

}
