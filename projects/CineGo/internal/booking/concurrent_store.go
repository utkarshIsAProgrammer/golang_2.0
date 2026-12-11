package booking

// ConcurrentStore is a compatibility name for the synchronized in-memory store.
type ConcurrentStore struct{ *MemoryStore }

func NewConcurrentStore() *ConcurrentStore { return &ConcurrentStore{NewMemoryStore()} }
func NewConcerrentStore() *ConcurrentStore { return NewConcurrentStore() }
