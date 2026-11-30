package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

type Data struct {
	// struct tags keeps json mapping explicit, used to pick a few specific fields out of a large JSON
	Bot       bool   `json:"bot"`
	User      string `json:"user"`
	ServerURL string `json:"server_url"`
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hi there, from server!")
}

func main() {
	// fetch data in separate thread to avoid blocking this main thread
	go fetchWikipediaUrl()

	// server listening to /status endpoint
	http.HandleFunc("/status", statusHandler)
	port := ":7000"
	log.Printf("Starting server on %s", port)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func fetchWikipediaUrl() {
	url := "https://stream.wikimedia.org/v2/stream/recentchange"

	//1. build the request in memory
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	req.Header.Set("User-Agent", "BackendWorkshopWikiApp/1.0 (backendworkshop@email.com)")

	//2. send actual request and fetch the response
	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {

		//3. read the response
		scanner := bufio.NewScanner(resp.Body)

		for scanner.Scan() {
			data := scanner.Text()
			if data != "" {
				parseData(data)
			}
		}

		serr := scanner.Err()
		if serr != nil {
			log.Printf("Stream stopped due to an error: %v", serr)
		} else {
			log.Println("Stream closed by server.")
		}
	} else {
		log.Println("status code fetched", resp.Status)
	}

}

func parseData(data string) {
	if strings.HasPrefix(data, "data: ") {
		jdata := strings.TrimPrefix(data, "data:")

		var d Data
		err := json.Unmarshal([]byte(jdata), &d)
		if err != nil {
			log.Printf("Error parsing json: %v", err)
		} else {

			log.Printf("%+v", d)
		}
	}

}
