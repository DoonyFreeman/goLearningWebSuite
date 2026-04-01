package main

import (
	"fmt"
	"net/http"
	// for using templates from html files
	"html/template"
)
// Create a struct
type User struct {
	Name  string
	Age uint16
	Money int16
	Avg_Grades, Happiness float64
	Hobbies []string
}


//methods
// method for showing all info
func (u User) getAllInfo() string {
	return fmt.Sprintf("User name is: %s. He is %d and he" +
	 " has money equal: %d", u.Name, u.Age, u.Money)
}
// method for changing name
// star for pointer receiver, because we want to change the value of the struct field
func (u *User) setName(newName string) {
	u.Name = newName
}

func home_page(w http.ResponseWriter, r *http.Request) {
	bob := User{
		"Bob",
		25,
		-50,
		4.1,
		0.8,
		[]string{"football", "programming", "cooking"},
	}
	// bob.setName("Alex")
	// fmt.Fprintf(w, bob.getAllInfo())
// for using templates from html files
	tmpl, _ := template.ParseFiles("templates/home_page.html")
	tmpl.Execute(w, bob)

}

func contacts_page(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Contact information goes here.")
}

func handleRequest() {
	http.HandleFunc("/", home_page)
	http.HandleFunc("/contacts/", contacts_page)
	http.ListenAndServe(":8080", nil)
}
func main() {

	// var bob User= ...

	// bob := User{
	// 	name: "Bob",
	// 	age: 25,
	// 	money: -50,
	// 	avg_grades: 4.1,
	// 	happiness: 0.8,
	// }

	



	handleRequest()
}





