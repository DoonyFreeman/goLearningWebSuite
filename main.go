package main

import (
	"fmt"
	"net/http"
)
// Create a struct
type User struct {
	name  string
	age uint16
	money int16
	avg_grades, happiness float64
}


//methods
// method for showing all info
func (u User) getAllInfo() string {
	return fmt.Sprintf("User name is: %s. He is %d and he" +
	 " has money equal: %d", u.name, u.age, u.money)
}
// method for changing name
// star for pointer receiver, because we want to change the value of the struct field
func (u *User) setName(newName string) {
	u.name = newName
}

func home_page(w http.ResponseWriter, r *http.Request) {
	bob := User{
		"Bob",
		25,
		-50,
		4.1,
		0.8,
	}
	bob.setName("Alex")
	fmt.Fprintf(w, bob.getAllInfo())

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





