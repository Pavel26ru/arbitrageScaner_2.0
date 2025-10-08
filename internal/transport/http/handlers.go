package http

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/Pavel26/scaner_2.0/internal/app"
	"github.com/Pavel26/scaner_2.0/internal/domain"
)

// scannerManager holds the state of active scanners.
type scannerManager struct {
	activeScanners map[string]context.CancelFunc
	mu             sync.RWMutex
}

// newScannerManager creates a new manager.
func newScannerManager() *scannerManager {
	return &scannerManager{
		activeScanners: make(map[string]context.CancelFunc),
	}
}

var manager = newScannerManager()

// addScanner registers a new scanner.
func (sm *scannerManager) addScanner(id string, cancel context.CancelFunc) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.activeScanners[id] = cancel
}

// stopScanner stops and removes a scanner.
func (sm *scannerManager) stopScanner(id string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	cancel, ok := sm.activeScanners[id]
	if !ok {
		return fmt.Errorf("scanner with ID '%s' not found or already stopped", id)
	}
	cancel()
	delete(sm.activeScanners, id)
	return nil
}

// StartHandler handles the /start endpoint.
func StartHandler(w http.ResponseWriter, r *http.Request) {
	var req domain.StartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "❌ Некорректный JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	id := fmt.Sprintf("%s-%s", req.Coin, strings.Join(req.Exchanges, "-"))

	manager.mu.RLock()
	_, exists := manager.activeScanners[id]
	manager.mu.RUnlock()
	if exists {
		http.Error(w, fmt.Sprintf("scanner with ID '%s' is already running", id), http.StatusConflict)
		return
	}

	cfgs := app.LoadConfig(req.Exchanges)
	exs := make(map[string]domain.Exchange)
	for _, name := range req.Exchanges {
		ex, err := app.NewExchange(name, cfgs[name])
		if err != nil {
			log.Printf("❌ Ошибка при создании биржи '%s': %v", name, err)
			continue
		}
		exs[name] = ex
	}

	if len(exs) < 2 {
		http.Error(w, "❌ Для сканирования требуется как минимум две биржи", http.StatusInternalServerError)
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	manager.addScanner(id, cancel)

	go func() {
		app.RunScanner(ctx, exs, req)
		manager.stopScanner(id)
	}()

	response := fmt.Sprintf("✅ Scanner started with ID: %s", id)
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(response)); err != nil {
		log.Printf("⚠️ Ошибка при записи ответа: %v", err)
	}
}

// StopHandler handles the /stop endpoint.
func StopHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "query parameter 'id' is required", http.StatusBadRequest)
		return
	}

	if err := manager.stopScanner(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	response := fmt.Sprintf("✅ Scanner with ID '%s' requested to stop.", id)
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(response)); err != nil {
		log.Printf("⚠️ Ошибка при записи ответа: %v", err)
	}
}
