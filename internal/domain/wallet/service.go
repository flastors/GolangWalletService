package wallet

import (
	"context"
	"fmt"
	"hash/fnv"
	"log"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

const NumWorkers = 8

type BalanceOperation struct {
	WalletID   uuid.UUID
	Amount     int
	IsNegative bool
	Timestamp  int64
	ResultCh   chan error
}

type WalletWorker struct {
	shardID int
	repo    WalletRepository
	ops     chan BalanceOperation
	queue   []*BalanceOperation
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func NewWalletWorker(shardID int, repo WalletRepository) *WalletWorker {
	ctx, cancel := context.WithCancel(context.Background())
	return &WalletWorker{
		shardID: shardID,
		repo:    repo,
		ops:     make(chan BalanceOperation, 1000), // буфер на 1000 операций
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (w *WalletWorker) dispathcer() {
	defer w.wg.Done()
	for {
		select {
		case <-w.ctx.Done():
			return
		case op, ok := <-w.ops:
			if !ok {
				return
			}
			w.mu.Lock()
			w.queue = append(w.queue, &op)
			sort.SliceStable(w.queue, func(i, j int) bool {
				return w.queue[i].Timestamp < w.queue[j].Timestamp
			})
			w.mu.Unlock()
		}
	}
}

func (w *WalletWorker) Start() {
	w.wg.Add(1)
	go w.dispathcer()
	w.wg.Add(1)
	go w.worker()
}

func (w *WalletWorker) worker() {
	defer w.wg.Done()

	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			w.mu.Lock()
			if len(w.queue) == 0 {
				w.mu.Unlock()
				continue
			}
			queueLen := len(w.queue)
			if queueLen > 1 {
				queueLen = queueLen / 2
			}
			for i := 0; i < queueLen; i++ {
				op := w.queue[i]
				if op.IsNegative {
					wallet, err := w.repo.FindByID(w.ctx, op.WalletID)
					if err != nil {
						op.ResultCh <- err
						close(op.ResultCh)
						continue
					}
					if wallet.Balance < op.Amount {
						op.ResultCh <- ErrInsufficientFunds
						close(op.ResultCh)
						continue
					}
				}
				// Выполняем операцию БД
				err := w.repo.UpdateBalance(w.ctx, op.WalletID, op.Amount, op.IsNegative)

				op.ResultCh <- err
				close(op.ResultCh)
			}
			w.queue = w.queue[queueLen:]
			w.mu.Unlock()
		}
	}
}

func (w *WalletWorker) Stop(timeout time.Duration) error {
	w.cancel()
	done := make(chan struct{})

	go func() {
		w.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-time.After(timeout):
		return fmt.Errorf("worker %d timeout", w.shardID)
	}
}

type ShardedWalletService interface {
	UpdateBalance(ctx context.Context, walletID uuid.UUID, amount int, isNegative bool, timestamp int64) error
}
type shardedWalletService struct {
	workers []*WalletWorker
	repo    WalletRepository
	mu      sync.RWMutex
}

func NewShardedWalletService(repo WalletRepository) *shardedWalletService {
	svc := &shardedWalletService{
		workers: make([]*WalletWorker, NumWorkers),
		repo:    repo,
	}

	for i := 0; i < NumWorkers; i++ {
		svc.workers[i] = NewWalletWorker(i, repo)
		svc.workers[i].Start()
	}

	return svc
}

func (w *shardedWalletService) getShard(walletID uuid.UUID) int {
	h := fnv.New32a()
	h.Write(walletID[:])
	return int(h.Sum32() % NumWorkers)
}

func (s *shardedWalletService) UpdateBalance(ctx context.Context, walletID uuid.UUID, amount int, isNegative bool, timestamp int64) error {
	worker := s.workers[s.getShard(walletID)]

	resultCh := make(chan error, 1)

	select {
	case worker.ops <- BalanceOperation{
		WalletID:   walletID,
		Amount:     amount,
		IsNegative: isNegative,
		Timestamp:  timestamp,
		ResultCh:   resultCh,
	}:
	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case err := <-resultCh:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *shardedWalletService) Stop(timeout time.Duration) error {
	_, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	for _, worker := range s.workers {
		worker.cancel()
	}

	for _, worker := range s.workers {
		if err := worker.Stop(timeout); err != nil {
			log.Printf("worker %d failed to stop: %v", worker.shardID, err)
		}
	}

	return nil
}
