package logs

import (
	"fmt"
	"os"
	"time"
)

type LogType string

const (
	ADD    LogType = "ADD"
	DELETE LogType = "REMOVE"
)

type Log struct {
	path    string
}

func NewLogger(path string) (*Log, error) {
	return &Log{
		path: path + ".log",
	}, nil
}

func (l *Log) Add(message string , action LogType) error {

	lf , err := os.OpenFile(l.path, os.O_RDWR | os.O_APPEND | os.O_CREATE , 0664)   
	if err != nil { 
		return err
	}  
	defer lf.Close()
	
	record := fmt.Sprintf("[%v] : %v || %v", action , message , time.Now()) 
	
	_ , err = lf.Write([]byte(record)) 
	if err != nil{ 
		return err
	}
	
	return lf.Sync()
}
