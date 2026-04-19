package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

var jsonRes UserInfo
var email string
var password string

var upitData Upit
var upitStanja UpitStanja

const requestURL string = "https://lpa.gov.rs/upitstanja/upit"

func init() {
	// _, isset := os.LookupEnv("API_KEY")

	// if !isset {
	// 	log.Fatal("API_KEY UNSET")
	// }
}

func main() {

	ports := ":8080"

	http.HandleFunc("/", perfMiddleware(HandleJSONRequestParams))

	str := fmt.Sprintf("Server is running at %q", ports)
	fmt.Println(str)
	log.Fatal(http.ListenAndServe(ports, nil))

}

func worker(done chan bool) {
	// fmt.Print("working...")
	time.Sleep(time.Second)
	// fmt.Println("done")

	done <- true
}
