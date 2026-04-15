package handler

type Response struct {
	Message string `json:"message"`
	Errors  string `json:"errors,omitempty"`
}

func ResponseHanlder(msg, errors string) *Response {

	return &Response{
		Message: msg,
		Errors:  errors,
	}
}
