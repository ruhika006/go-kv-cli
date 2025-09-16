// sends get and set requests

package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main(){

	if len(os.Args) < 3 {
		fmt.Print("Incorrect command\n Usage: ./client <node> <command> [args...]")
	}

	command := os.Args[2]

	switch command{
	case "get":
		if len(os.Args)!=4{
			fmt.Println(" Usage: ./client <node> get key")
			return
		}
		node := os.Args[1]
		key := os.Args[3]
		doGet(node, key)

	case "set":
		if len(os.Args)!=5{
			fmt.Println(" Usage: ./client <node> set key value")
			return
		}
		node := os.Args[1]
		key := os.Args[3]
		value := os.Args[4]
		doSet(node, key, value)

	default:
		fmt.Println("Unknown command")

	}
}

func doGet(node, key string) {

	url := "http://" + node + "/get?key=" + key
	
	// send request.
	resp, err := http.Get(url)
	if err!=nil{
		fmt.Printf("error during get request: %v", err)
		return
	}

	defer resp.Body.Close()

	// read
	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))
}

func doSet(node, key, value string) {


	url := "http://" + node + "/set?key="+key + "&value=" +value 
	// send request
	resp, err := http.Get(url) 
	if err!=nil{
		fmt.Printf("error during get request: %v", err)
		return
	}

	defer resp.Body.Close()

	// read and print response.
	body, _:= io.ReadAll(resp.Body)
	fmt.Println("Set return is:  ", string(body))
}