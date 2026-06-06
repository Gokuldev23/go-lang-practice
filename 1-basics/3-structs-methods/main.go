package main

import (
	"fmt"
)

type User struct {
	ID    int
	Name  string
	Email string
}

func main() {
	var user = User{ID: 1, Name: "Gokul", Email: "gokularise@gmail.com"}
	var name = user.Greet()
	fmt.Printf("%+v,%s\n", user, name)
	user.Rename("Gokul Venkat")
	p := &user
	p.Email = "works@gmail.com"
	fmt.Printf("%+v\n", user)
}

func (u User) Greet() string {
	return "Hi, I'm " + u.Name
}

func (u *User) Rename(newName string) {
	u.Name = newName
}
