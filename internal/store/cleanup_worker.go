package store

import (
	"context"
	"sync"
)

type CleanupWorker struct {
	mu    sync.Mutex
	calls int
}

// Run 处理来自 ticks 的清理 tick，直到 ctx 被取消或 ticks 被关闭。
// 一旦 ctx 被取消，Run 不再处理任何新 tick 并尽快返回，
// 以保证取消后调用数停止增长、关闭流程快速结束。
func (w *CleanupWorker) Run(ctx context.Context, ticks <-chan struct{}, processed chan<- struct{}, done chan<- struct{}) {
	defer close(done)
	for {
		// 优先检查取消信号：已取消则立即退出，不再消费新 tick。
		select {
		case <-ctx.Done():
			return
		default:
		}

		select {
		case <-ctx.Done():
			// 收到取消，丢弃剩余 tick 并退出。
			return
		case tick, ok := <-ticks:
			if !ok {
				// 输入通道关闭，正常退出。
				return
			}
			_ = tick
			w.mu.Lock()
			w.calls++
			w.mu.Unlock()
			// 向下游投递处理完成信号，同时响应取消，避免无消费者时永久阻塞。
			select {
			case processed <- struct{}{}:
			case <-ctx.Done():
				return
			}
		}
	}
}

func (w *CleanupWorker) Calls() int { w.mu.Lock(); defer w.mu.Unlock(); return w.calls }
