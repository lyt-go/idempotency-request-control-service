package service

import (
	"context"

	"idempotencyservice/internal/store"
)

// CleanupRuntime 包装 CleanupWorker，负责驱动后台清理循环的生命周期。
// Start 时记录的 ctx 取消后，后台 Run 会在 ctx.Done() 上尽快退出；
// Stop 提供阻塞式的关闭入口，等待 worker 真正退出后再返回。
type CleanupRuntime struct {
	worker    *store.CleanupWorker
	ticks     chan struct{}
	processed chan struct{}
	done      chan struct{}
	cancel    context.CancelFunc
}

func NewCleanupRuntime(worker *store.CleanupWorker) *CleanupRuntime {
	return &CleanupRuntime{worker: worker, ticks: make(chan struct{}, 4), processed: make(chan struct{}, 4), done: make(chan struct{})}
}

// Start 启动后台清理 goroutine。传入的 ctx 被取消（请求超时 / 服务关闭等）
// 会传递到 worker.Run，使其停止处理新 tick 并尽快退出。
func (r *CleanupRuntime) Start(ctx context.Context) {
	runCtx, cancel := context.WithCancel(ctx)
	r.cancel = cancel
	go r.worker.Run(runCtx, r.ticks, r.processed, r.done)
}

// Tick 投递一个清理 tick。worker 已退出（done 已关闭）后不再投递，避免向
// 正在关闭的通道塞入新 tick 而永久阻塞。
func (r *CleanupRuntime) Tick() {
	select {
	case r.ticks <- struct{}{}:
	case <-r.done:
	}
}

func (r *CleanupRuntime) Processed() <-chan struct{} { return r.processed }
func (r *CleanupRuntime) Done() <-chan struct{}      { return r.done }

// CloseInput 关闭 ticks 通道，供需要主动结束输入的场景使用。
func (r *CleanupRuntime) CloseInput() { close(r.ticks) }

// Stop 取消后台 ctx 并等待 worker 退出，确保关闭流程快速、干净地结束。
// 未调用 Start 或重复调用都是安全的。
func (r *CleanupRuntime) Stop() {
	// 未 Start（cancel 为空）时直接返回，避免在永远不会关闭的 done 上阻塞。
	if r.cancel == nil {
		return
	}
	r.cancel()
	<-r.done
}
