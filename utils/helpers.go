package utils 

type Response struct { 
	Status  string   `json:"status"`    
	Message string   `json:"message,omitempty"`
	Data    any      `json:"data,omitempty"` 
} 

func NewResponse(status, message string, data any ) Response { 
	return Response{Status: status, Message: message, Data: data} 
} 