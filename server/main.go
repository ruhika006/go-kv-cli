package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

var (
	store = make(map[string]string)
	// mu    sync.RWMutex              // lock. TODO
)



func handleGet(w http.ResponseWriter, r *http.Request){

	key := r.URL.Query().Get("key")

	value, ok := store[key]
	
	log.Printf("key %s, value %s, ok %v", key, value, ok)

	if !ok{
		log.Printf("Key %s", key)
		http.Error(w, "key not found", http.StatusNotFound)
        return
	}
	w.Write([]byte(value))
}


func handleSet(w http.ResponseWriter, r *http.Request){

	key := r.URL.Query().Get("key") 
	value := r.URL.Query().Get("value")

	if key == "" || value == "" {
        http.Error(w, "missing key or value parameter", http.StatusBadRequest)
        return
    }

	// check if key is already present.
	v, ok:= store[key]
	if ok{
		if v == value{
			w.Write([]byte("Already present "))
		}
	}

	// update. 
	store[key] = value

	by, err:= json.Marshal(store)
	if err!=nil{
		fmt.Println("error while marshaling", err)
	}

	// write file:
	error := os.WriteFile("db.json", by, 0777)
	if error!=nil{
		fmt.Println("error while writing to a file", error)
	}

	fmt.Println("MAP", store)

	// response.
	w.Write([]byte("OK"))
}

func main(){

	fmt.Println("Starting Server")
	addr := "localhost:8080"

	// Check file exists - to load the keys from db.txt. 
	// If file does not exist, it is created while writing/adding keys.
	_, err := os.Stat("db.json")
	exist:= os.IsExist(err)

	if exist{

		// read file:
		content, err:= os.ReadFile("db.json")
		if err!=nil{
			fmt.Println("err while reading", err)
		}

		e := json.Unmarshal(content, &store)
		if e!=nil{
			fmt.Println("Error during unmarshaling", e)
		}

	}

	
	http.HandleFunc("/get", handleGet)
	http.HandleFunc("/set", handleSet)

	http.ListenAndServe(addr, nil) 
	
}







/* Note: 

ListenAndServe starts the server and blocks forever. The two HandleFunc should be above.

Make it persistent: 
i.e even if you restart the server, the previous set keys are present somewhere and loaded.
To make it persistent, you need to store the data somewhere outside the process,
and reload it when the server starts.
*/