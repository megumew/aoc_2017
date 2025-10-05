package util

import (
	"log"
	"os"
)


func Read_input(file_path string) string{
    input, err := os.ReadFile(file_path)
        if err != nil {
            log.Fatal(err)
        }
    return string(input)
}

