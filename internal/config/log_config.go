package config

import (
	"log"
	"os"
)

func GetLogger() *log.Logger {
	var file *os.File
	var err error

	file, err = os.OpenFile("error.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal(err.Error())
	}

	return log.New(file, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
}
