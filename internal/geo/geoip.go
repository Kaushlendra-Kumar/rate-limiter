package geo

import (
	"log"
	"net"
	"sync"

	"github.com/oschwald/geoip2-golang"
)

// GeoIPService handles IP geolocation
type GeoIPService struct {
	db    *geoip2.Reader
	cache map[string]*Location
	mu    sync.RWMutex
}

// Location represents geographic location
type Location struct {
	Country     string
	CountryCode string
	City        string
	Continent   string
	Latitude    float64
	Longitude   float64
}

// NewGeoIPService creates a new GeoIP service
func NewGeoIPService(dbPath string) (*GeoIPService, error) {
	db, err := geoip2.Open(dbPath)
	if err != nil {
		log.Printf("⚠️  GeoIP database not found, geographic features disabled: %v", err)
		return &GeoIPService{
			cache: make(map[string]*Location),
		}, nil
	}

	log.Println("🌍 GeoIP service initialized")
	return &GeoIPService{
		db:    db,
		cache: make(map[string]*Location),
	}, nil
}

// Lookup returns location for an IP address
func (g *GeoIPService) Lookup(ipStr string) (*Location, error) {
	if g.db == nil {
		return &Location{Country: "Unknown", CountryCode: "XX"}, nil
	}

	// Check cache first
	g.mu.RLock()
	if loc, exists := g.cache[ipStr]; exists {
		g.mu.RUnlock()
		return loc, nil
	}
	g.mu.RUnlock()

	ip := net.ParseIP(ipStr)
	if ip == nil {
		return &Location{Country: "Unknown", CountryCode: "XX"}, nil
	}

	record, err := g.db.City(ip)
	if err != nil {
		return &Location{Country: "Unknown", CountryCode: "XX"}, err
	}

	loc := &Location{
		Country:     record.Country.Names["en"],
		CountryCode: record.Country.IsoCode,
		City:        record.City.Names["en"],
		Continent:   record.Continent.Names["en"],
		Latitude:    record.Location.Latitude,
		Longitude:   record.Location.Longitude,
	}

	// Cache the result
	g.mu.Lock()
	g.cache[ipStr] = loc
	g.mu.Unlock()

	return loc, nil
}

// IsBlocked checks if country is blocked
func (g *GeoIPService) IsBlocked(ipStr string, blockedCountries []string) bool {
	loc, err := g.Lookup(ipStr)
	if err != nil || loc == nil {
		return false // Fail open
	}

	for _, country := range blockedCountries {
		if loc.CountryCode == country {
			return true
		}
	}
	return false
}

// Close closes the GeoIP database
func (g *GeoIPService) Close() error {
	if g.db != nil {
		return g.db.Close()
	}
	return nil
}