package helpers

import (
	"log"
	"runtime"
)

func LogError(err error, logger *log.Logger) {
	pc, file, line, _ := runtime.Caller(1)
	fn := runtime.FuncForPC(pc)

	logger.Printf("[ERROR] %s:%d %s: %v", file, line, fn.Name(), err)
	log.Printf("[ERROR] %s:%d %s: %v", file, line, fn.Name(), err)
}
