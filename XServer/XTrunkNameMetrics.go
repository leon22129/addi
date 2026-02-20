package XServer

import (
	CONFIG "Translator/XSERVICE/CONFIG"
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

// TrunkNameCache provides caching for trunk name lookups with 5-minute TTL
type TrunkNameCache struct {
	mu         sync.RWMutex
	cache      map[string]string    // trunk_id -> trunk_name
	lastUpdate map[string]time.Time // trunk_id -> last_update_time
	ttl        time.Duration        // 5 minute cache expiration
}

// NewTrunkNameCache creates a new trunk name cache
func NewTrunkNameCache() *TrunkNameCache {
	return &TrunkNameCache{
		cache:      make(map[string]string),
		lastUpdate: make(map[string]time.Time),
		ttl:        5 * time.Minute,
	}
}

// Get retrieves a trunk name from cache if valid
func (tnc *TrunkNameCache) Get(trunkID string) (string, bool) {
	tnc.mu.RLock()
	defer tnc.mu.RUnlock()

	name, exists := tnc.cache[trunkID]
	if !exists {
		return "", false
	}

	// Check if cache entry is still valid (5-minute TTL)
	if time.Since(tnc.lastUpdate[trunkID]) > tnc.ttl {
		return "", false
	}

	return name, true
}

// Set stores a trunk name in cache
func (tnc *TrunkNameCache) Set(trunkID, trunkName string) {
	tnc.mu.Lock()
	defer tnc.mu.Unlock()

	tnc.cache[trunkID] = trunkName
	tnc.lastUpdate[trunkID] = time.Now()
}

// Global trunk name cache instance
var trunkNameCache = NewTrunkNameCache()

// getFallbackTrunkName returns the standard fallback format
// Centralized to eliminate code duplication
func getFallbackTrunkName(trunkID string) string {
	if trunkID == "" {
		return "trunk_unknown"
	}
	return fmt.Sprintf("trunk_%s", trunkID)
}

// GetTrunkName implements the trunk name retrieval hierarchy
// Priority order:
// 1. Use SIPTrunk.TrunkName if available
// 2. Database lookup with caching (non-blocking for performance)
// 3. Fallback format "trunk_<trunk_id>"
func GetTrunkName(trunk *CONFIG.SIPTrunk, db *gorm.DB) string {
	if trunk == nil {
		log.Warn().Msg("GetTrunkName: trunk is nil")
		return "trunk_unknown"
	}

	// 1. Use trunk.TrunkName if available (fastest path)
	if trunk.TrunkName != "" {
		log.Debug().
			Str("trunk_id", trunk.ID).
			Str("trunk_name", trunk.TrunkName).
			Msg("Using trunk name from SIPTrunk struct")
		return trunk.TrunkName
	}

	// 2. Check cache for previous DB lookup
	if cachedName, found := trunkNameCache.Get(trunk.ID); found {
		log.Debug().
			Str("trunk_id", trunk.ID).
			Str("cached_name", cachedName).
			Msg("Using cached trunk name")
		return cachedName
	}

	// 3. Attempt database lookup (async for performance)
	if db != nil {
		go func() {
			retrievedName := getTrunkNameFromDB(trunk.ID, db)
			nameToCache := retrievedName
			if retrievedName == "" {
				nameToCache = getFallbackTrunkName(trunk.ID)
				log.Warn().
					Str("trunk_id", trunk.ID).
					Str("trunk_name", nameToCache).
					Msg("Trunk name not found in database")
			} else {
				log.Info().
					Str("trunk_id", trunk.ID).
					Str("retrieved_name", retrievedName).
					Msg("Trunk name retrieved from database and cached")
			}
			trunkNameCache.Set(trunk.ID, nameToCache)
		}()
	}

	// 4. Return immediate fallback (ensures no SIP performance impact)
	fallback := getFallbackTrunkName(trunk.ID)
	log.Debug().
		Str("trunk_id", trunk.ID).
		Str("trunk_name", fallback).
		Msg("Using fallback trunk name format")
	return fallback
}

// getTrunkNameFromDB performs database lookup for trunk name
func getTrunkNameFromDB(trunkID string, db *gorm.DB) string {
	defer func() {
		if r := recover(); r != nil {
			log.Error().
				Interface("panic", r).
				Str("trunk_id", trunkID).
				Msg("Panic in getTrunkNameFromDB - handling gracefully")
		}
	}()

	if db == nil {
		log.Warn().
			Str("trunk_id", trunkID).
			Msg("Database connection is nil, cannot retrieve trunk name")
		return ""
	}

	// Create context with timeout to prevent hanging
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var trunkName string
	query := "SELECT trunk_name FROM siptrunk WHERE id = ? AND deleted_at = 0"

	err := db.WithContext(ctx).Raw(query, trunkID).Row().Scan(&trunkName)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Warn().
				Str("trunk_id", trunkID).
				Msg("Trunk not found in database")
		} else if err == context.DeadlineExceeded {
			log.Error().
				Str("trunk_id", trunkID).
				Msg("Database query timeout during trunk name lookup")
		} else {
			log.Error().
				Err(err).
				Str("trunk_id", trunkID).
				Msg("Database error while retrieving trunk name")
		}
		return ""
	}

	if trunkName == "" {
		log.Warn().
			Str("trunk_id", trunkID).
			Msg("Trunk name is empty in database")
		return ""
	}

	log.Debug().
		Str("trunk_id", trunkID).
		Str("trunk_name", trunkName).
		Msg("Successfully retrieved trunk name from database")
	return trunkName
}

// ResolveTrunkName provides a centralized method for trunk name resolution
// with database type assertion and operation logging
func ResolveTrunkName(trunk *CONFIG.SIPTrunk, db interface{}, operation string) string {
	if trunk == nil {
		log.Warn().Str("operation", operation).Msg("Trunk profile is nil during trunk name resolution")
		return "trunk_unknown"
	}

	// Handle database type assertion
	var gormDB *gorm.DB
	if db != nil {
		var ok bool
		if gormDB, ok = db.(*gorm.DB); !ok {
			log.Warn().
				Str("trunk_id", trunk.ID).
				Str("operation", operation).
				Msg("Database interface type assertion failed")
		}
	} else {
		log.Debug().
			Str("trunk_id", trunk.ID).
			Str("operation", operation).
			Msg("Database not available")
	}

	// Use the main GetTrunkName function (no duplication)
	return GetTrunkName(trunk, gormDB)
}

// Legacy functions kept for backward compatibility (used in tests)
// These are simple wrappers around the optimized logic

// ValidateTrunkNameNotEmpty validates that trunk name is not empty
func ValidateTrunkNameNotEmpty(trunkName string, trunkID string) bool {
	if trunkName == "" {
		log.Warn().
			Str("trunk_id", trunkID).
			Msg("Validation failed: trunk name is empty when recording metrics")
		return false
	}
	return true
}

// HandleTrunkNameFailure provides fallback behavior (uses centralized function)
func HandleTrunkNameFailure(trunkID string, operation string) string {
	fallback := getFallbackTrunkName(trunkID)
	log.Warn().
		Str("trunk_id", trunkID).
		Str("operation", operation).
		Str("trunk_name", fallback).
		Msg("Trunk name operation failed")
	return fallback
}
