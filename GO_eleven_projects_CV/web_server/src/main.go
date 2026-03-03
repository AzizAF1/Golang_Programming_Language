// build a simple web server
package main

import (
	"fmt"
	"log"
	"net/http"
)

/* Remarks :
   POST /submit?lang=en

   body conatins : username=Ali&password=1234

   r.Form = {
  "lang":     ["en"],
  "username": ["Ali"],
  "password": ["1234"],
}

r.PostForm = {
  "username": ["Ali"],
  "password": ["1234"],
}
  So r.Form is everything, r.PostForm is only what came in the body.
*/

func formHandler(w http.ResponseWriter, r *http.Request) {
	// line to check if the post request is correct form or no
	// When you call r.ParseForm() in Go: You're telling Go:
	// 👉 "Please look at the request — both the URL and the body — and grab all the form fields."

	if err := r.ParseForm(); err != nil {
		http.Error(w, "error not valid format entered", http.StatusBadRequest)
		return
	}
	// now if everything is okay
	fmt.Fprintf(w, "Post request Successful")
	name := r.FormValue("name")
	address := r.FormValue("address")
	fmt.Fprintf(w, "Name = %s\n", name)
	fmt.Fprintf(w, "Address = ", address)
}

// request is something that the user sends to the server
// response is what the server sends back to the user
// !!!! r is a pointer to the request
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// first check if the user is sending the request /hello or not and handle the situations
	if r.URL.Path != "/hello" {
		http.Error(w, "Error 404 1", http.StatusNotFound)
		return
	}

	// when you /hello in the browser by default is a Get method
	if r.Method != "GET" {
		http.Error(w, "Error 404 2", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintf(w, "hello, Aziz!")
}

func main() {

	//func FileServer(root FileSystem) Handler
	//FileServer returns a handler that serves HTTP requests with the contents of the file system rooted at root.
	fileserver := http.FileServer(http.Dir("./statuc"))
	http.Handle("/", fileserver)
	http.HandleFunc("/form", formHandler)
	http.HandleFunc("/hello", helloHandler)

	fmt.Printf("Starting Server")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}

}
