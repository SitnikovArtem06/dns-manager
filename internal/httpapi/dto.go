package httpapi

type dnsRequest struct {
	IP string `json:"ip"`
}

type dnsResponse struct {
	Servers []string `json:"servers,omitempty"`
	Error   string   `json:"error,omitempty"`
}
