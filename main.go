package main

import (
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

type ratelimiter struct {
	tokens     float64
	time       time.Time
	maxtokens  float64
	refillrate float64
	mutex      sync.Mutex
}

func newRL(maxtokens, refillrate float64) *ratelimiter {
	return &ratelimiter{
		tokens:     maxtokens,
		maxtokens:  maxtokens,
		refillrate: refillrate,
		time:       time.Now(),
	}
}
func (r *ratelimiter) refilltokens() {
	now := time.Now()
	duration := now.Sub(r.time).Seconds()
	tokenstoadd := duration * r.refillrate
	r.tokens += tokenstoadd
	if r.tokens > r.maxtokens {
		r.tokens = r.maxtokens
	}
	r.time = now
}
func (r *ratelimiter) Allow() bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.refilltokens()

	if r.tokens >= 1 {
		r.tokens--
		return true
	}
	return false
}

type iprl struct {
	limiters map[string]*ratelimiter
	mutex    sync.Mutex
}

func IPRL() *iprl {
	return &iprl{
		limiters: make(map[string]*ratelimiter),
	}
}

func (i *iprl) getlimiter(ip string) *ratelimiter {
	i.mutex.Lock()
	defer i.mutex.Unlock()
	limiter, exists := i.limiters[ip]
	if !exists {
		limiter = newRL(3, 0.05)
		i.limiters[ip] = limiter

	}
	return limiter

}
func RatelimitMiddleware(iprl *iprl, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "invalid ip", http.StatusInternalServerError)
			return
		}

		limiter := iprl.getlimiter(ip)
		if limiter.Allow() {
			next(w, r)
		} else {
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
		}
	}
}

func handleRequest(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintf(w, "request processed succesfully at %v\n", time.Now())

}

func main() {
	ipRl := IPRL()

	mux := http.NewServeMux()
	mux.HandleFunc("/", RatelimitMiddleware(ipRl, handleRequest))
	fmt.Println("server on 8080")
	http.ListenAndServe(":8080", mux)
}
