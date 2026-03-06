package session

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"

	"receipt/internal/db"
)

const cookieName = "sid"

type CartItem struct {
	ItemID      int64
	Code        string
	Description string
	Price       float64
	Quantity    int
}

func (c CartItem) Subtotal() float64 { return c.Price * float64(c.Quantity) }

type Session struct {
	mu               sync.Mutex
	Cart             []CartItem
	ConfirmedStudent *db.Student
}

func (s *Session) AddOrIncrement(item CartItem) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, ci := range s.Cart {
		if ci.Code == item.Code {
			s.Cart[i].Quantity += item.Quantity
			return
		}
	}
	s.Cart = append(s.Cart, item)
}

func (s *Session) UpdateQuantity(code string, qty int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, ci := range s.Cart {
		if ci.Code == code {
			if qty <= 0 {
				s.Cart = append(s.Cart[:i], s.Cart[i+1:]...)
			} else {
				s.Cart[i].Quantity = qty
			}
			return
		}
	}
}

func (s *Session) Remove(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, ci := range s.Cart {
		if ci.Code == code {
			s.Cart = append(s.Cart[:i], s.Cart[i+1:]...)
			return
		}
	}
}

func (s *Session) Total() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var total float64
	for _, ci := range s.Cart {
		total += ci.Subtotal()
	}
	return total
}

// Snapshot returns a copy of the cart and total (safe to read outside the lock).
func (s *Session) Snapshot() ([]CartItem, float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cart := make([]CartItem, len(s.Cart))
	copy(cart, s.Cart)
	var total float64
	for _, ci := range cart {
		total += ci.Subtotal()
	}
	return cart, total
}

// CartQuantity returns the current quantity in the cart for a given item ID (0 if absent).
func (s *Session) CartQuantity(itemID int64) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, ci := range s.Cart {
		if ci.ItemID == itemID {
			return ci.Quantity
		}
	}
	return 0
}

func (s *Session) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Cart = nil
	s.ConfirmedStudent = nil
}

// Store is an in-memory session store keyed by a random cookie value.
type Store struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

func NewStore() *Store {
	return &Store{sessions: make(map[string]*Session)}
}

func (st *Store) GetOrCreate(w http.ResponseWriter, r *http.Request) *Session {
	cookie, err := r.Cookie(cookieName)
	if err == nil {
		st.mu.RLock()
		s, ok := st.sessions[cookie.Value]
		st.mu.RUnlock()
		if ok {
			return s
		}
	}

	id := newID()
	s := &Session{}
	st.mu.Lock()
	st.sessions[id] = s
	st.mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return s
}

func newID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
