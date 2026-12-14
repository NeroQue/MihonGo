package ui

import "sync"

type Route struct {
	Kind string
	ID   string
}

type Router struct {
	mu    sync.Mutex
	stack []Route
}

func NewRouter() *Router {
	return &Router{stack: []Route{{Kind: "library"}}}
}

func (r *Router) Go(route Route) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stack = append(r.stack, route)
}

func (r *Router) Replace(route Route) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.stack) == 0 {
		r.stack = []Route{route}
		return
	}
	r.stack[len(r.stack)-1] = route
}

func (r *Router) Back() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.stack) <= 1 {
		return false
	}
	r.stack = r.stack[:len(r.stack)-1]
	return true
}

func (r *Router) Current() Route {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.stack) == 0 {
		return Route{}
	}
	return r.stack[len(r.stack)-1]
}

func (r *Router) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.stack)
}
