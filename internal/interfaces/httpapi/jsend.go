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
	return JSendSuccess{}
}

func Fail(code, message string, fields map[string][]string) JSendFail {
	return JSendFail{}
}

func Error(code, message string) JSendError {
	return JSendError{}
}
