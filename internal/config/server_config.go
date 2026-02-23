package config

import "os"

var SERVER_PORT string = os.Getenv("HOST_PORT")
