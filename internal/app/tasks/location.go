package tasks

import (
	"sync"
	"time"
)

// A sort often uses the same few zones for hundreds of different instants.
// Cache the rules, never a fixed offset. Expire even hot entries so a
// long-lived process picks up installed tzdata changes on the next reload.
const locationLifetime = time.Second

type locationCache struct {
	mu      sync.Mutex
	entries [8]struct {
		zone   *time.Location
		loaded time.Time
	}
	next int
}

var dueLocations locationCache

func loadNamedLocation(name string) (*time.Location, error) {
	if name == "UTC" {
		return time.UTC, nil
	}
	return dueLocations.load(name)
}

func (c *locationCache) load(name string) (*time.Location, error) {
	c.mu.Lock()
	for i := range c.entries {
		entry := &c.entries[i]
		if entry.zone != nil && entry.zone.String() == name && time.Since(entry.loaded) < locationLifetime {
			zone := entry.zone
			c.mu.Unlock()
			return zone, nil
		}
	}
	c.mu.Unlock()

	// Do filesystem I/O outside the lock. Failures must remain retryable.
	started := time.Now()
	zone, err := time.LoadLocation(name)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	// Refresh in place. A concurrent miss may already have loaded newer rules.
	for i := range c.entries {
		entry := &c.entries[i]
		if entry.zone != nil && entry.zone.String() == name {
			if started.After(entry.loaded) {
				entry.zone, entry.loaded = zone, started
			}
			return entry.zone, nil
		}
	}
	entry := &c.entries[c.next]
	entry.zone, entry.loaded = zone, started
	c.next = (c.next + 1) % len(c.entries)
	return zone, nil
}
