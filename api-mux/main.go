package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)


type User struct{
	ID int `json:"id"`
	Name string `json:"name"`
}

func main(){

	muxRouter := mux.NewRouter()

	muxRouter.HandleFunc("/users", getUsers).Methods("GET")
	fmt.Println("api is on :8080")
	log.Fatal(http.ListenAndServe(":8080", muxRouter))
}
func getUsers(w http.ResponseWriter, r *http.Request) {

  w.Header().Set("Content-Type", "application/json")
  json.NewEncoder(w).Encode([]User{
	{
	ID: 1,
	Name: "Sidh",
  },
  {
	ID: 2,
	Name: "Lyni",
  },
 })
 }


