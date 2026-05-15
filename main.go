package main

import (
	"html/template"
	"log"
	"net/http"
)

type LoginPageData struct {
	Error string
}

var tmpl = template.Must(template.ParseFiles("templates/login.html"))

func loginPage(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:

		tmpl.Execute(w, nil)

	case http.MethodPost:

		username := r.FormValue("username")
		password := r.FormValue("password")

		// mock validate
		if username == "admin" && password == "1234" {

			w.Write([]byte("Login Success"))

			return
		}

		data := LoginPageData{
			Error: "username หรือ password ไม่ถูกต้อง",
		}

		tmpl.Execute(w, data)
	}
}

func main() {

	http.HandleFunc("/", loginPage)

	log.Println("Server running at :8080")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		log.Fatal(err)
	}
}
