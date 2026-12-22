package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type ServerLog struct {
	Level   string `json:"level"`
	Service string `json:"service"`
	Message string `json:"message"`
}


func main(){
	file,err := os.Open("server.log")

	if err != nil{
		log.Fatalf("Failed to open file: %v",err)
	}

	defer file.Close();

	errorCounts:= make(map[string]int)

	scanner := bufio.NewScanner(file)

	for scanner.Scan(){
		line:= scanner.Bytes()

		var data ServerLog

		err := json.Unmarshal(line,&data)

		if err != nil{
			log.Printf("skipping invalid JSON line: %v", err)
			continue
		}

		if data.Level == "ERROR"{
			fmt.Printf("[%s] %s\n",data.Service,data.Message)
			errorCounts[data.Service]++
		}
			

	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("error reading file: %v", err)
	}

		fmt.Println("\n--- Error Summary ---")

		for service,count := range errorCounts{
			fmt.Printf("%s: %d errors\n", service, count)
		}
}

// func main() {
// 	file, err := os.Open("server.log")
// 	if err != nil {
// 		log.Fatalf("failed to open file: %v", err)
// 	}

// 	defer file.Close()

// 	errorCounts := make(map[string]int)

// 	scanner := bufio.NewScanner(file)

// 	for scanner.Scan() {
// 		line := scanner.Bytes() 

// 		var data ServerLog
// 		err := json.Unmarshal(line, &data)
// 		if err != nil {
// 			log.Printf("skipping invalid JSON line: %v", err)
// 			continue
// 		}

// 		if data.Level == "ERROR" {
// 			fmt.Printf("[%s] %s\n", data.Service, data.Message)
// 			errorCounts[data.Service]++
// 		}
// 	}

// 	if err := scanner.Err(); err != nil {
// 		log.Fatalf("error reading file: %v", err)
// 	}

// 	fmt.Println("\n--- Error Summary ---")
// 	for service, count := range errorCounts {
// 		fmt.Printf("%s: %d errors\n", service, count)
// 	}
// }
