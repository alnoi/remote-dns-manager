package dns

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"sync"
)

var ErrServerNotFound = errors.New("dns server not found")

type Manager struct {
	mu      sync.RWMutex
	storage Storage
}

func NewManager(storage Storage) *Manager {
	return &Manager{storage: storage}
}

func (m *Manager) List(ctx context.Context) ([]netip.Addr, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	lines, err := m.readLines(ctx)
	if err != nil {
		return nil, err
	}

	servers := make([]netip.Addr, 0, len(lines))
	for _, line := range lines {
		if line.hasServer {
			servers = append(servers, line.server)
		}
	}

	return servers, nil
}

func (m *Manager) Add(ctx context.Context, server netip.Addr) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	lines, err := m.readLines(ctx)
	if err != nil {
		return err
	}
	for _, line := range lines {
		if line.hasServer && line.server == server {
			return nil
		}
	}

	lines = append(lines, resolvLine{server: server, hasServer: true})

	return m.storage.Write(ctx, renderResolvConf(lines))
}

func (m *Manager) Remove(ctx context.Context, server netip.Addr) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	lines, err := m.readLines(ctx)
	if err != nil {
		return err
	}

	removed := false
	filtered := lines[:0]
	for _, line := range lines {
		if line.hasServer && line.server == server {
			removed = true
			continue
		}
		filtered = append(filtered, line)
	}

	if !removed {
		return fmt.Errorf("%w: %s", ErrServerNotFound, server)
	}

	return m.storage.Write(ctx, renderResolvConf(filtered))
}

func (m *Manager) readLines(ctx context.Context) ([]resolvLine, error) {
	data, err := m.storage.Read(ctx)
	if err != nil {
		return nil, err
	}

	lines, err := parseResolvConf(data)
	if err != nil {
		return nil, err
	}

	return lines, nil
}
