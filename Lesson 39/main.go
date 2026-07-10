// JSON Marshal, Unmarshal, and Encoding/Decoding

package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type User struct {
	ID          int      `json:"userId"`
	Name        string   `json:"name,omitempty"`
	Email       string   `json:"email"`
	Password    string   `json:"-"`
	Age         int      `json:"age"`
	Permissions []string `json:"roles"`
}

type Person struct {
	Name       string   `json:"fullName"`
	Age        int      `json:"yearsOld,omitempty"`
	Languages  []string `json:"spokenLanguages"`
	Occupation string   `json:"occupation"`
}

type JsonUser struct {
	Name   string `json:"fullName"`
	Age    int    `json:"age"`
	Active bool   `json:"status"`
}

func main() {
	// JSON marshal data
	u := User{
		ID:          1,
		Name:        "Muhammad Talha Khalid",
		Email:       "talhakhalid2424@gmail.com",
		Password:    "GoLang@123",
		Age:         27,
		Permissions: []string{"admin", "manager"},
	}

	b, err := json.Marshal(u)
	if err != nil {
		fmt.Println("error marshaling JSON:", err)
		panic(err)
	}

	fmt.Println(string(b))

	// JSON unmarshal data
	jsonData := `{"fullName":"Zaid Mansoor","yearsOld":28,"spokenLanguages":["English","Urdu"],"occupation":"Web Developer"}`

	var person Person

	err2 := json.Unmarshal([]byte(jsonData), &person)
	if err2 != nil {
		fmt.Println("error unmarshaling JSON:", err2)
		panic(err2)
	}

	fmt.Printf("Name: %s\n", person.Name)
	fmt.Printf("Age: %d\n", person.Age)
	fmt.Printf("Languages: %s\n", person.Languages)
	fmt.Printf("Occupation: %s\n", person.Occupation)

	p := JsonUser{
		Name:   "Muhammad Talha Khalid",
		Age:    27,
		Active: true,
	}

	// JSON encoding data

	f, err := os.Create("user.json")
	if err != nil {
		fmt.Println("error encoding error", err)
		panic(err)
	}

	defer f.Close()

	encoder := json.NewEncoder(f)
	err3 := encoder.Encode(p)
	if err3 != nil {
		fmt.Println("error encoding error", err3)
		panic(err3)
	}

	// JSON decoding data
	fr, err := os.Open("user.json")
	if err != nil {
		fmt.Println("error encoding error", err)
		panic(err)
	}

	defer fr.Close()

	decoder := json.NewDecoder(fr)
	err4 := decoder.Decode(&p)
	if err4 != nil {
		fmt.Println("error encoding error", err4)
		panic(err4)
	}

	fmt.Println(p)

}
