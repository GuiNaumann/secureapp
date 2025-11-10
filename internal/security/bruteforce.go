package security

import (
	"log"
	"sync"
	"time"
)

type entry struct {
	Count      int       // TODO: quantidade de tentativas falhas
	BlockUntil time.Time // TODO: momento até quando está bloqueado
}

// TODO: Armazena tentativas e bloqueios de login em memória
type BruteStore struct {
	mu           sync.Mutex // TODO: garante acesso concorrente seguro
	m            map[string]*entry
	maxAttempts  int           // TODO: máximo de tentativas permitidas
	blockTime    time.Duration // TODO: tempo de bloqueio após atingir limite
	cleanupEvery time.Duration // TODO: intervalo de limpeza da memória
}

// TODO: Inicializa store de brute-force + inicia rotina de limpeza
func NewBruteStore(maxAttempts int, blockTime time.Duration) *BruteStore {
	b := &BruteStore{
		m:            make(map[string]*entry),
		maxAttempts:  maxAttempts,
		blockTime:    blockTime,
		cleanupEvery: 5 * time.Minute,
	}

	log.Printf("brute:init maxAttempts=%d blockTime=%s", maxAttempts, blockTime)

	// TODO: limpeza automática de registros expirados
	go b.cleanupLoop()

	return b
}

// TODO: Verifica se login pode continuar ou se deve bloquear
func (b *BruteStore) Allow(key string) (bool, time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	e, ok := b.m[key]
	if !ok {
		log.Printf("brute:allow key=%s result=allow (new)", key)
		return true, 0
	}

	// TODO: se já existir um bloqueio ativo → mantém bloqueado
	if now.Before(e.BlockUntil) {
		wait := e.BlockUntil.Sub(now)
		log.Printf("brute:allow key=%s result=blocked wait=%s", key, wait)
		return false, wait
	}

	// TODO: caso contrário, pode tentar login normalmente
	log.Printf("brute:allow key=%s result=allow count=%d", key, e.Count)
	return true, 0
}

// TODO: Registra tentativa falha e aplica bloqueio se estourar limite
func (b *BruteStore) Increment(key string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	e, ok := b.m[key]
	if !ok {
		e = &entry{Count: 0}
		b.m[key] = e
		log.Printf("brute:increment key=%s event=new_entry", key)
	}

	// TODO: se já está bloqueado → não altera nada
	if now.Before(e.BlockUntil) {
		log.Printf("brute:increment key=%s event=still_blocked until=%s", key, e.BlockUntil)
		return
	}

	// TODO: aumenta contagem
	e.Count++
	log.Printf("brute:increment key=%s count=%d", key, e.Count)

	// TODO: aplica bloqueio se chegou no máximo
	if e.Count >= b.maxAttempts {
		e.BlockUntil = now.Add(b.blockTime)
		e.Count = 0
		log.Printf("brute:block key=%s blocked_until=%s", key, e.BlockUntil)
	}
}

// TODO: Reseta tentativas após login bem sucedido
func (b *BruteStore) Reset(key string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	_, ok := b.m[key]
	if ok {
		delete(b.m, key)
		log.Printf("brute:reset key=%s event=deleted", key)
	} else {
		log.Printf("brute:reset key=%s event=no_entry", key)
	}
}

// TODO: Remove registros expirados da memória periodicamente
func (b *BruteStore) cleanupLoop() {
	for {
		time.Sleep(b.cleanupEvery)
		b.mu.Lock()

		now := time.Now()
		for k, v := range b.m {
			if v.Count == 0 && now.After(v.BlockUntil) {
				delete(b.m, k)
				log.Printf("brute:cleanup key=%s event=removed", k)
			}
		}

		b.mu.Unlock()
	}
}
