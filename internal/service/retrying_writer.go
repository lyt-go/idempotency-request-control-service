package service

import (
	"errors"

	"idempotencyservice/internal/store"
)

// maxAttempts 限定临时失败时的最大调用次数：首次 + 至多一次重试。
// 拒绝类错误立即终止，不计入重试预算。
const maxAttempts = 2

// RetryingWriter 负责向下游写入结果，并在临时失败时重试。
//
// 错误分类与重试约定：
//   - 拒绝类错误（store.ErrRejected）：下游明确拒绝，立即停止，不重试。
//   - 临时失败（store.ErrTemporary）：可重试，最多再调用一次。
//   - 其它未知错误：视为不可重试，立即停止。
//
// 副作用计数 effects 仅在下一次调用覆盖前一次结果时自增——
// 即"发布"一次结果才算一次副作用，失败不发布、不计数，
// 因此"临时失败一次再成功"最终只发布一次结果。
type RetryingWriter struct {
	adapter *store.DownstreamAdapter
	effects int
}

func NewRetryingWriter(adapter *store.DownstreamAdapter) *RetryingWriter {
	return &RetryingWriter{adapter: adapter}
}

func (w *RetryingWriter) Write() error {
	var last error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		err := w.adapter.Call()
		if err == nil {
			// 成功：发布一次结果，记一次副作用，停止重试。
			w.effects++
			return nil
		}
		// 失败：不发布结果，故不产生副作用，不在此处自增 effects。
		last = err

		// 拒绝类错误与不可重试错误立即终止，避免无谓重试与副作用扩散。
		if !w.isRetryable(err) {
			return last
		}
		// 仅临时失败会进入下一次循环（重试一次）。
	}
	return last
}

// isRetryable 判断错误是否值得重试：仅临时失败可重试。
// 拒绝类错误（ErrRejected）与未知错误一律不可重试。
func (w *RetryingWriter) isRetryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, store.ErrRejected) {
		return false
	}
	return errors.Is(err, store.ErrTemporary)
}

func (w *RetryingWriter) Effects() int { return w.effects }
