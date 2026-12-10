package agent

import (
	"bytes"
	"io"
	"net/http"

	"github.com/ZhangJieran/Doremi/internal/logger"
)

type Agent struct {
	Model   string
	BaseUrl string
	APIKey  string
}



// http.NewRequest要求请求体是io.Reader类型   
// 将字符串json包装成io.Reader
func (a *Agent) set_body(json string) io.Reader {
	ByteJson := []byte(json)
	return bytes.NewReader(ByteJson)
}

// 构建请求并发送，拿到响应
func (a *Agent) Send(head *http.Header,json_body string) (resp *http.Response,err error) {
	// 构建Post方法的请求:
	// 先把json_body转换成io.Reader
	body := a.set_body(json_body)
	request,err := http.NewRequest(http.MethodPost, a.BaseUrl,body)
	if err!=nil {
		logger.Logger.Debug("Doremi/internal/agent/model.go Send:NewRequest() failed",err)
		return nil,err
	}
	// 处理请求头
	// 根据openai文档,api key应放在请求头
	// 强制请求头Conten-Type为json,防止传入的head没写或误写
	request.Header = head.Clone()
	request.Header.Set("Authorization","Bearer "+a.APIKey)
	request.Header.Set("Content-Type", "application/json")

	// 发送请求
	client := &http.Client{}
	resp,err = client.Do(request)
	if err!=nil {
		logger.Logger.Debug("Doremi/internal/agent/model.go Send:Can not send to LLM",err)
		return nil,err 
	}
	
	return resp,nil
}
