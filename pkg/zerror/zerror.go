package zerror

import "encoding/json"

type StudyError struct {
	code    string
	msg     string
	hasCode bool
}

func NewByMsg(msg string) error {
	return &StudyError{msg: msg, hasCode: false}
}

func NewByCode(code string, msg ...string) error {
	m := ""
	if len(msg) > 0 {
		m = msg[0]
	}
	return &StudyError{
		code:    code,
		msg:     m,
		hasCode: true,
	}

}

func (e *StudyError) Error() string {
	if e == nil {
		return ""
	}
	if !e.hasCode {
		return e.msg
	}

	if e.msg == "" {
		return ""
	}

	return "ErrCode:" + e.code + "; ErrMsg:" + e.msg + ";"
}

func (e *StudyError) MarshalJSON() ([]byte, error) {
	if e == nil || !e.hasCode {
		return []byte("{}"), nil
	}

	payload := struct {
		ErrCode string `json:"err_code"`
		ErrMsg  string `json:"err_msg,omitempty"`
	}{
		ErrCode: e.code,
		ErrMsg:  e.msg,
	}

	return json.Marshal(payload)
}
