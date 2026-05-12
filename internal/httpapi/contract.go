package httpapi

type DNSService interface {
	List() ([]string, error)
	Add(ip string) error
	Remove(ip string) error
}
