package state

import (
	"errors"
	"math/rand/v2"
	"sync"
)

type LongURL string
type ShortCode string

type State struct {
	mu        sync.Mutex
	Redirects map[ShortCode]LongURL
}

var state *State

// Get state singleton
func GetState() *State {
	if state == nil {
		state = &State{
			Redirects: make(map[ShortCode]LongURL),
		}
	}
	return state
}

func (s *State) GetRedirect(shortCode ShortCode) (LongURL, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if longUrl, exists := s.Redirects[shortCode]; exists {
		return longUrl, nil
	}
	return "", errors.New("short code does not exist")
}

func (s *State) AddRedirect(longUrl LongURL) (ShortCode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		shortCode := generateShortCode()
		if _, exists := state.Redirects[shortCode]; !exists {
			state.Redirects[shortCode] = longUrl
			return shortCode, nil
		}
	}
}

func generateShortCode() ShortCode {
	chars := "abcdefghijklmnopqrstuvwxyz0123456789"
	length := 6
	result := make([]byte, length)
	for i := range result {
		randIndex := rand.IntN(len(chars))
		result[i] = chars[randIndex]
	}
	return ShortCode(result)
}

func (s *State) RemoveRedirect(shortCode ShortCode) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Redirects, shortCode)
}
