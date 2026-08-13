package define

import (
	"messier/app/model"
	"messier/app/model/request"
)

type GetMessage struct {
	CommName     string `json:"commName"`     //
	CollName     string `json:"collName"`     //
	NodeName     string `json:"nodeName"`     //
	CommType     string `json:"commType"`     //
	NodeProtocol string `json:"nodeProtocol"` //
	request.PageReq
}

type MessageFormat struct {
	Total int                          `json:"total"`
	Page  int                          `json:"page"`
	List  []*model.GuardMessageFailLog `json:"list"`
}
