package httpapi

type JSendSuccess struct {
	Status string      `json:"status"`
	Data   interface{} `json:"data"`
}

type JSendFail struct {
	Status string      `json:"status"`
	Data   interface{} `json:"data"`
}

type JSendError struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

func Success(data interface{}) JSendSuccess {
	return JSendSuccess{
		Status: "success",
		Data:   data,
	}
}

type FailureData struct {
	Code    string              `json:"code"`
	Message string              `json:"message"`
	Fields  map[string][]string `json:"fields,omitempty"`
}

func Fail(code, message string, fields map[string][]string) JSendFail {
	return JSendFail{
		Status: "fail",
		Data: FailureData{
			Code:    code,
			Message: message,
			Fields:  fields,
		},
	}
}

func Error(code, message string) JSendError {
	return JSendError{
		Status:  "error",
		Message: message,
		Code:    code,
	}
}
