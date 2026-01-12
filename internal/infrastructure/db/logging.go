package db

import "log"

type OpLogger struct{}

func (l OpLogger) Error(op string, err error) {
	if err == nil {
		return
	}
	log.Printf("db %s failed: %v", op, err)
}
