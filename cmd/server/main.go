package main

import (
	"github.com/ZhangJieran/Doremi/internal/logger"
)

func main() {

	logger.Logger.Debug("test","Debug")
	logger.Logger.Info("test","Info")
	logger.Logger.Warn("test","Warn")
	logger.Logger.Error("test","Error")

}



