package service

import (
	"context"

	"idempotencyservice/internal/store"
)

type RequestCollector struct{ source store.RequestStream }

func (c RequestCollector) Collect(ctx context.Context, values []string) ([]string, error) {
	results, errorsCh := c.source.Stream(values)
	var collected []string
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case value, ok := <-results:
			if !ok {
				// 结果流结束（正常完成或被拒绝后关闭）。
				return collected, nil
			}
			collected = append(collected, value)
		case err, ok := <-errorsCh:
			// 遇到拒绝：及时结束本批结果流并把拒绝返回给调用方，
			// 否则只会一直等到 ctx 超时，且后续内容也收不到。
			if !ok {
				return collected, nil
			}
			return collected, err
		}
	}
}
