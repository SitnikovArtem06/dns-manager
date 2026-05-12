package cli

type dnsRequest struct {
	IP string `json:"ip"`
}

type dnsResponse struct {
	Servers []string `json:"servers"`
	Error   string   `json:"error,omitempty"`
}
