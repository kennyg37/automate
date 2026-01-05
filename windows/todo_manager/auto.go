package main

import (
	"os"
	"os/exec"
	"log"
)

func main() {
	// check if the variable exists
	value, exists := os.LookupEnv("TODO_PATH")
	if !exists {
		log.Fatalf("app could not find a file to run")
	}

	cmd := exec.Command("cmd","/C",value)
	err := cmd.Run()

	if err != nil {
		log.Fatal(err)
	}
}