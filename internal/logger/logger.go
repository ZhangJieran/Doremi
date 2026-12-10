package logger

import (
	"log/slog"
	"os"
	"fmt"
)


// 自定义Slog级别
const FatalLevel = slog.Level(12)
// OffLeval 表示不输出日志
// 由于slog.Level的语义是“能被输出的,最低等级的日志”
// 因此如果要实现所有都不输出,OffLevel的值应该最大
const OffLevel = slog.Level(16)

func SlogLevel(level string) slog.Level {
	switch level {
	case "DEBUG":
		return slog.LevelDebug
	case "INFO":
		return slog.LevelInfo
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	case "FATAL":
		return FatalLevel
	case "" :
		return OffLevel
	default:
		slog.Error("logger error!please check environment var in Doreni/.env")
		os.Exit(-1)
		return 0
	}
}



type LoggerManager struct {
/*
	输出位置分为两种：stderr,指定日志文件
	SlogStderr 负责输出日志到stderr
	SlogFile   负责输出日志到SlogFile
*/
	SlogStderr  *slog.Logger
	SlogFile    *slog.Logger
}

func (l *LoggerManager) Debug(msg string,args ...any) {
	l.SlogStderr.Debug(msg,args...)
	l.SlogFile.Debug(msg,args...)
}
func (l *LoggerManager) Info(msg string,args ...any) {
	l.SlogStderr.Info(msg,args...)
	l.SlogFile.Info(msg,args...)
}
func (l *LoggerManager) Warn(msg string,args ...any) {
	l.SlogStderr.Warn(msg,args...)
	l.SlogFile.Warn(msg,args...)
}
func (l *LoggerManager) Error(msg string,args ...any) {
	l.SlogStderr.Error(msg,args...)
	l.SlogFile.Error(msg,args...)
}
func (l *LoggerManager) Fatal(msg string,args ...any) {
	l.SlogStderr.Error(msg,args...)
	l.SlogFile.Error(msg,args...)
	os.Exit(-1)
}


func CreateLogger() *LoggerManager {

	fmt.Println(os.Getenv("LOG_FILE"),"----")
	file,err := os.OpenFile( os.Getenv("LOG_FILE"),os.O_CREATE|os.O_WRONLY|os.O_APPEND,0777 )
	if err!=nil {
		fmt.Println("Doremi/internal/logger/logger.go GetLogger: Can not open log file",err)
		os.Exit(-1)
	}

	// 创建两个slog实例，低于环境变量指定等级的日志不输出
	logger := &LoggerManager {
		SlogStderr : slog.New(
			slog.NewTextHandler(
				os.Stderr,
				&slog.HandlerOptions{ Level:SlogLevel(os.Getenv("LOG_LEVEL_STDERR")) },
			),
		),

		SlogFile   : slog.New(
			slog.NewTextHandler(
				file,
				&slog.HandlerOptions{ Level:SlogLevel(os.Getenv("LOG_LEVEL_FILE")) },
			),
		),
	}
	return logger
}


var Logger = CreateLogger()
