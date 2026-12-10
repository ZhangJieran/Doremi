package logger
import (
	"testing"
)

func Test_logger(t *testing.T) {
	Logger.Debug("test","Debug")
	Logger.Info("test","Info")
	Logger.Warn("test","Warn")
	Logger.Error("test","Error")
}