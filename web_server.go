package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func index(w http.ResponseWriter, r *http.Request) {
	var p1 = person{Name: "wick", Age: 21}
	fmt.Fprintf(w, "name : %s\n", p1.Name)
	fmt.Fprintf(w, "age  : %d\n", p1.Age)

}

func jsonHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var p1 = person{Name: "wick", Age: 21}
	json.NewEncoder(w).Encode(p1)

}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "halo!")
	})

	http.HandleFunc("/index", index)
	http.HandleFunc("/json", jsonHandler)

	fmt.Println("starting web server at http://localhost:3002/")
	http.ListenAndServe(":3002", nil)
}
