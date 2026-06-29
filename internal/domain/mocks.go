package domain

import (
	"context"
	"sync"
)

// MockURLRepository implements URLRepository for tests with concurrency-safe locking.
type MockURLRepository struct {
	mu               sync.Mutex
	URLs             map[string]*URL
	Aliases          map[string]*URL
	Clicks           map[string][]*Click
	CreateErr        error
	GetByAliasVal    *URL
	GetByAliasErr    error
	GetByShortKeyVal *URL
	GetByShortKeyErr error
	SaveClickErr     error
	GetAnalyticsErr  error
}

// NewMockURLRepository returns a new initialized MockURLRepository.
func NewMockURLRepository() *MockURLRepository {
	return &MockURLRepository{
		URLs:    make(map[string]*URL),
		Aliases: make(map[string]*URL),
		Clicks:  make(map[string][]*Click),
	}
}

func (m *MockURLRepository) Create(ctx context.Context, u *URL) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.CreateErr != nil {
		return m.CreateErr
	}
	m.URLs[u.ShortKey] = u
	if u.Alias != "" {
		m.Aliases[u.Alias] = u
	}
	return nil
}

func (m *MockURLRepository) GetByShortKey(ctx context.Context, shortKey string) (*URL, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.GetByShortKeyErr != nil {
		return nil, m.GetByShortKeyErr
	}
	if m.GetByShortKeyVal != nil {
		return m.GetByShortKeyVal, nil
	}
	u, ok := m.URLs[shortKey]
	if !ok {
		return nil, ErrURLNotFound
	}
	return u, nil
}

func (m *MockURLRepository) GetByAlias(ctx context.Context, alias string) (*URL, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.GetByAliasErr != nil {
		return nil, m.GetByAliasErr
	}
	if m.GetByAliasVal != nil {
		return m.GetByAliasVal, nil
	}
	u, ok := m.Aliases[alias]
	if !ok {
		return nil, ErrURLNotFound
	}
	return u, nil
}

func (m *MockURLRepository) SaveClick(ctx context.Context, click *Click) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.SaveClickErr != nil {
		return m.SaveClickErr
	}
	m.Clicks[click.ShortKey] = append(m.Clicks[click.ShortKey], click)
	return nil
}

func (m *MockURLRepository) GetAnalytics(ctx context.Context, shortKey string) (int64, []*Click, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.GetAnalyticsErr != nil {
		return 0, nil, m.GetAnalyticsErr
	}
	clicks, ok := m.Clicks[shortKey]
	if !ok {
		if _, ok := m.URLs[shortKey]; !ok {
			if _, ok := m.Aliases[shortKey]; !ok {
				return 0, nil, ErrURLNotFound
			}
		}
	}
	return int64(len(clicks)), clicks, nil
}

// MockCacheRepository implements CacheRepository for tests with safety lockings.
type MockCacheRepository struct {
	mu     sync.Mutex
	Cache  map[string]*URL
	Seq    uint64
	SeqErr error
	GetErr error
	SetErr error
}

// NewMockCacheRepository returns a new initialized MockCacheRepository.
func NewMockCacheRepository() *MockCacheRepository {
	return &MockCacheRepository{
		Cache: make(map[string]*URL),
	}
}

func (m *MockCacheRepository) Set(ctx context.Context, key string, url *URL) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.SetErr != nil {
		return m.SetErr
	}
	m.Cache[key] = url
	return nil
}

func (m *MockCacheRepository) Get(ctx context.Context, key string) (*URL, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.GetErr != nil {
		return nil, m.GetErr
	}
	u, ok := m.Cache[key]
	if !ok {
		return nil, ErrURLNotFound
	}
	return u, nil
}

func (m *MockCacheRepository) Delete(ctx context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.Cache, key)
	return nil
}

func (m *MockCacheRepository) GetNextSequence(ctx context.Context) (uint64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.SeqErr != nil {
		return 0, m.SeqErr
	}
	m.Seq++
	return m.Seq, nil
}
