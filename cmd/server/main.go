package main

import (
	"fmt"
	// "github.com/joho/godotenv"
	
	"github.com/ZhangJieran/Doremi/internal/logger"
)

func main() {
	// step1 加载环境变量
	fmt.Println("准备加载环境变量")
	// if err:=godotenv.Load("../../.env");err!=nil {
	// 	fmt.Println("Load .env fail",err)
	// 	return 
	// }

	logger.Logger.Debug("test","Debug")
	logger.Logger.Info("test","Info")
	logger.Logger.Warn("test","Warn")
	logger.Logger.Error("test","Error")



}



