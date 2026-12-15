// Copyright 1999-2020 Alibaba Group Holding Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package trpc

import (
	"context"

	sentinel "github.com/alibaba/sentinel-golang/api"
	"github.com/alibaba/sentinel-golang/core/base"
	"trpc.group/trpc-go/trpc-go/filter"
)

// SentinelServerFilter returns a new trpc server filter wrapped with Sentinel entry.
// Default resource name is {CalleeServiceName}:{ServerRPCName}.
func SentinelServerFilter(opts ...Option) filter.ServerFilter {
	options := newServerOptions(opts)
	return func(ctx context.Context, req interface{}, next filter.ServerHandleFunc) (rsp interface{}, err error) {
		resourceName := options.resourceExtract(ctx, req)
		entry, blockErr := sentinel.Entry(
			resourceName,
			sentinel.WithResourceType(base.ResTypeRPC),
			sentinel.WithTrafficType(base.Inbound),
		)
		if blockErr != nil {
			return options.serverBlockFallback(ctx, req, blockErr)
		}
		defer entry.Exit()

		rsp, err = next(ctx, req)
		if err != nil {
			sentinel.TraceError(entry, err)
		}
		return rsp, err
	}
}
