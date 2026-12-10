package loadenv
import (  
	"github.com/joho/godotenv"
	"fmt"   // logger的创建依赖环境变量，此时环境变量还未加载，日志部分暂时交由fmt代劳 
)
func init() {
	// step1 加载环境变量
	if err:=godotenv.Load("../../.env");err!=nil {
		fmt.Println("Load .env fail",err)
		return 
	}
}