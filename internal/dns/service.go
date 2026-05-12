package dns

import (
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
)

type Service struct {
	path string
	mu   sync.Mutex
}

func NewService(path string) *Service {
	return &Service{
		path: path,
	}
}

func (s *Service) List() ([]string, error) {
	content, err := os.ReadFile(s.path)
	if err != nil {
		return nil, fmt.Errorf("read resolv conf: %w", err)
	}

	lines := strings.Split(string(content), "\n")

	servers := make([]string, 0, len(lines))

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)

		if len(fields) >= 2 && fields[0] == "nameserver" {
			servers = append(servers, fields[1])
		}
	}

	return servers, nil

}

func (s *Service) Add(ip string) error {
	if !isValidIp(ip) {
		return ErrInvalidIp
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	content, err := os.ReadFile(s.path)
	if err != nil {
		return fmt.Errorf("read resolv conf: %w", err)
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		fields := strings.Fields(strings.TrimSpace(line))

		if len(fields) >= 2 && fields[0] == "nameserver" && fields[1] == ip {
			return ErrAlreadyExists
		}
	}

	if err := s.backup(content); err != nil {
		return err
	}

	updatedContent := updateFileContent(content, ip)
	if err := s.writeAtomically(updatedContent); err != nil {
		return err
	}

	return nil

}

func (s *Service) Remove(ip string) error {
	if !isValidIp(ip) {
		return ErrInvalidIp
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	content, err := os.ReadFile(s.path)
	if err != nil {
		return fmt.Errorf("read resolv conf: %w", err)
	}

	lines := strings.Split(string(content), "\n")

	newLines := make([]string, 0, len(lines))
	found := false

	for _, line := range lines {
		fields := strings.Fields(strings.TrimSpace(line))

		if len(fields) >= 2 && fields[0] == "nameserver" && fields[1] == ip {
			found = true
			continue
		}

		newLines = append(newLines, line)

	}

	if !found {
		return ErrNotFound
	}

	if err := s.backup(content); err != nil {
		return err
	}

	newContent := strings.Join(newLines, "\n")

	if err := s.writeAtomically([]byte(newContent)); err != nil {
		return err
	}

	return nil
}

func isValidIp(ip string) bool {
	return net.ParseIP(ip) != nil
}

func (s *Service) backup(content []byte) error {
	backupPath := s.path + ".backup"
	perm := s.filePerm()

	if err := os.WriteFile(backupPath, content, perm); err != nil {
		return fmt.Errorf("create backup: %w", err)
	}

	return nil
}

func (s *Service) writeAtomically(content []byte) error {
	tmpPath := s.path + ".tmp"
	perm := s.filePerm()

	if err := os.WriteFile(tmpPath, content, perm); err != nil {
		return fmt.Errorf("write tmp resolv conf: %w", err)
	}

	if err := os.Rename(tmpPath, s.path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("replace resolv conf: %w", err)
	}

	return nil
}

func (s *Service) filePerm() os.FileMode {
	fileInfo, err := os.Stat(s.path)
	if err != nil {
		return 0644
	}

	return fileInfo.Mode().Perm()
}

func updateFileContent(content []byte, ip string) []byte {
	var builder strings.Builder
	builder.Write(content)

	if len(content) > 0 && content[len(content)-1] != '\n' {
		builder.WriteByte('\n')
	}

	builder.WriteString("nameserver ")
	builder.WriteString(ip)
	builder.WriteByte('\n')

	return []byte(builder.String())
}
