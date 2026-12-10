package agent

import (
	"fmt"
	"io"
	"net/http"
	"testing"
	"os"
)




func Test_Agent(t *testing.T) {
	var test_Agent = &Agent{
		Model:   os.Getenv("MODEL"),
		BaseUrl: os.Getenv("BASE_URL"),
		APIKey:  os.Getenv("API_KEY"),
	}
	fmt.Println(test_Agent.APIKey)

	var test_json string = `{
    "model":"` + test_Agent.Model + `",
    "messages": [
      	{
    		"role": "developer",
    		"content": "You are a helpful assistant."
  		},
   		{
     		"role": "user",
     		"content": "Hello!"
    	}
      ]
    }`




	temp, err := test_Agent.Send(&http.Header{}, test_json)
	if err != nil {
		t.Fatalf("%v", err)
	}
	if temp.StatusCode != 200 {
		t.Fatalf("状态码 %d", temp.StatusCode)
	}
	// 如果成功了,打印一下API 响应
	fmt.Println("------------------ API Response ------------------")
	con, _ := io.ReadAll(temp.Body)
	fmt.Println(string(con))
	fmt.Println("--------------------------------------------------")

}
