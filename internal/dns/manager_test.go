package dns

import (
	"context"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type memoryStorage struct {
	data   []byte
	writes int
}

func newMemoryStorage(data string) *memoryStorage {
	return &memoryStorage{data: []byte(data)}
}

func (s *memoryStorage) Read(context.Context) ([]byte, error) {
	return append([]byte(nil), s.data...), nil
}

func (s *memoryStorage) Write(_ context.Context, data []byte) error {
	s.writes++
	s.data = append(s.data[:0], data...)
	return nil
}

func TestManagerListReturnsNameservers(t *testing.T) {
	storage := newMemoryStorage(strings.Join([]string{
		"# managed by tests",
		"search example.local",
		"nameserver 1.1.1.1",
		"options ndots:1",
		"nameserver 2001:4860:4860::8888",
		"",
	}, "\n"))
	manager := NewManager(storage)

	got, err := manager.List(context.Background())
	require.NoError(t, err)

	want := []netip.Addr{
		netip.MustParseAddr("1.1.1.1"),
		netip.MustParseAddr("2001:4860:4860::8888"),
	}
	require.Equal(t, want, got)
}

func TestManagerAddPreservesExistingResolvConf(t *testing.T) {
	storage := newMemoryStorage(strings.Join([]string{
		"# comment",
		"",
		"search example.local",
		"nameserver 1.1.1.1",
		"options timeout:1 attempts:2",
	}, "\n"))
	manager := NewManager(storage)

	err := manager.Add(context.Background(), netip.MustParseAddr("8.8.8.8"))
	require.NoError(t, err)

	want := strings.Join([]string{
		"# comment",
		"",
		"search example.local",
		"nameserver 1.1.1.1",
		"options timeout:1 attempts:2",
		"nameserver 8.8.8.8",
		"",
	}, "\n")
	require.Equal(t, want, string(storage.data))
	require.Equal(t, 1, storage.writes)
}

func TestManagerAddExistingServerDoesNotWrite(t *testing.T) {
	original := "nameserver 1.1.1.1\n"
	storage := newMemoryStorage(original)
	manager := NewManager(storage)

	err := manager.Add(context.Background(), netip.MustParseAddr("1.1.1.1"))
	require.NoError(t, err)

	require.Equal(t, original, string(storage.data))
	require.Zero(t, storage.writes)
}

func TestManagerRemoveDeletesServerAndPreservesOtherLines(t *testing.T) {
	storage := newMemoryStorage(strings.Join([]string{
		"# comment",
		"nameserver 1.1.1.1",
		"search example.local",
		"nameserver 8.8.8.8",
		"options rotate",
		"",
	}, "\n"))
	manager := NewManager(storage)

	err := manager.Remove(context.Background(), netip.MustParseAddr("1.1.1.1"))
	require.NoError(t, err)

	want := strings.Join([]string{
		"# comment",
		"search example.local",
		"nameserver 8.8.8.8",
		"options rotate",
		"",
	}, "\n")
	require.Equal(t, want, string(storage.data))
	require.Equal(t, 1, storage.writes)
}

func TestManagerRemoveMissingServerReturnsErrServerNotFound(t *testing.T) {
	storage := newMemoryStorage("nameserver 1.1.1.1\n")
	manager := NewManager(storage)

	err := manager.Remove(context.Background(), netip.MustParseAddr("8.8.8.8"))
	require.ErrorIs(t, err, ErrServerNotFound)
	require.Zero(t, storage.writes)
}

func TestManagerReturnsErrorForInvalidNameserverInFile(t *testing.T) {
	storage := newMemoryStorage("nameserver not-an-ip\n")
	manager := NewManager(storage)

	_, err := manager.List(context.Background())
	require.ErrorContains(t, err, "parse nameserver")
}

func TestFileStorageWriteReplacesFileAndPreservesPermissions(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "resolv.conf")

	err := os.WriteFile(path, []byte("nameserver 1.1.1.1\n"), 0o600)
	require.NoError(t, err)

	storage := NewFileStorage(path)
	err = storage.Write(ctx, []byte("nameserver 8.8.8.8\n"))
	require.NoError(t, err)

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "nameserver 8.8.8.8\n", string(data))

	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}
