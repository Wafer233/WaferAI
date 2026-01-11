package handler

import "github.com/Wafer233/WaferAI/common/code"

// omitempty当字段为空的时候，不返回这个东西
type Response struct {
	StatusCode code.Code `json:"status_code"`
	StatusMsg  string    `json:"status_msg,omitempty"`
}

func (r *Response) CodeOf(code code.Code) Response {
	if r == nil {
		r = new(Response)
	}

	r.StatusCode = code
	r.StatusMsg = code.Msg()
	return *r
}

func (r *Response) Success() {
	r.CodeOf(code.CodeSuccess)
}
