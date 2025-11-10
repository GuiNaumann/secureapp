package logger

import (
	"encoding/json"
	"log"
	"os"
	"time"
)

var logFile *os.File

func InitLog(path string) error {
	var err error
	logFile, err = os.OpenFile(path+"/actions.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	log.SetOutput(logFile)
	return nil
}

func Log(action string, userID int64, extras map[string]interface{}) {
	entry := map[string]interface{}{
		"time":    time.Now().Format(time.RFC3339),
		"action":  action,
		"user_id": userID,
	}
	for k, v := range extras {
		entry[k] = v
	}
	b, _ := json.Marshal(entry)
	log.Println(string(b))
}
