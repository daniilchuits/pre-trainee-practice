package httpapi

type Customer struct {
	ID    int
	Name  string
	Email string
}

type respError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
