package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// DomainStore provides per-domain isolated atomic JSON persistence with independent
// read/write locks per domain file so concurrent background tasks (e.g. subscription refresh)
// never race with user edits in another domain (e.g. DNS or selectors).
type DomainStore struct {
	BaseDir string
	mu      sync.Mutex
	locks   map[string]*sync.RWMutex
}

func NewDomainStore(baseDir string) *DomainStore {
	return &DomainStore{
		BaseDir: baseDir,
		locks:   make(map[string]*sync.RWMutex),
	}
}

func (s *DomainStore) lockFor(domain string) *sync.RWMutex {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locks == nil {
		s.locks = make(map[string]*sync.RWMutex)
	}
	l, ok := s.locks[domain]
	if !ok {
		l = &sync.RWMutex{}
		s.locks[domain] = l
	}
	return l
}

func (s *DomainStore) domainPath(domain string) (string, error) {
	d := strings.TrimSpace(domain)
	if d == "" || strings.ContainsAny(d, "/\\..") {
		return "", fmt.Errorf("invalid storage domain %q", domain)
	}
	return filepath.Join(s.BaseDir, d+".json"), nil
}

// Load reads and decodes a domain JSON file into dst. Returns (false, nil) if the file does not exist yet.
func (s *DomainStore) Load(domain string, dst any) (bool, error) {
	p, err := s.domainPath(domain)
	if err != nil {
		return false, err
	}
	l := s.lockFor(domain)
	l.RLock()
	defer l.RUnlock()

	raw, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return false, fmt.Errorf("decode domain %s: %w", domain, err)
	}
	return true, nil
}

// Save atomically writes src as formatted JSON into the domain file with mode 0640.
func (s *DomainStore) Save(domain string, src any) error {
	p, err := s.domainPath(domain)
	if err != nil {
		return err
	}
	l := s.lockFor(domain)
	l.Lock()
	defer l.Unlock()

	if err := os.MkdirAll(s.BaseDir, 0o750); err != nil {
		return err
	}
	b, err := json.MarshalIndent(src, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o640); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}
