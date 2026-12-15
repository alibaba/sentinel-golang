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

	"github.com/alibaba/sentinel-golang/core/base"
	"trpc.group/trpc-go/trpc-go/codec"
)

// Option is a function that configures the options.
type Option func(*options)

type options struct {
	resourceExtract     func(ctx context.Context, req interface{}) string
	serverBlockFallback func(ctx context.Context, req interface{}, blockErr *base.BlockError) (interface{}, error)
	clientBlockFallback func(ctx context.Context, req, rsp interface{}, blockErr *base.BlockError) error
}

func formatResourceName(serviceName, rpcName string) string {
	switch {
	case serviceName != "" && rpcName != "":
		return serviceName + ":" + rpcName
	case serviceName != "":
		return serviceName
	case rpcName != "":
		return rpcName
	default:
		return "unknown"
	}
}

// DefaultServerResourceExtract extracts the server-side resource name from trpc context.
// Default resource name format is: {CalleeServiceName}:{ServerRPCName}.
func DefaultServerResourceExtract(ctx context.Context, req interface{}) string {
	msg := codec.Message(ctx)
	if msg == nil {
		return "unknown"
	}
	rpcName := msg.ServerRPCName()
	if rpcName == "" {
		rpcName = msg.ClientRPCName()
	}
	return formatResourceName(msg.CalleeServiceName(), rpcName)
}

// DefaultClientResourceExtract extracts the client-side resource name from trpc context.
// Default resource name format is: {CalleeServiceName}:{ClientRPCName}.
func DefaultClientResourceExtract(ctx context.Context, req interface{}) string {
	msg := codec.Message(ctx)
	if msg == nil {
		return "unknown"
	}
	rpcName := msg.ClientRPCName()
	if rpcName == "" {
		rpcName = msg.ServerRPCName()
	}
	return formatResourceName(msg.CalleeServiceName(), rpcName)
}

// DefaultServerBlockFallback is the default server-side block fallback function.
// It returns nil response and the block error.
func DefaultServerBlockFallback(ctx context.Context, req interface{}, blockErr *base.BlockError) (interface{}, error) {
	return nil, blockErr
}

// DefaultClientBlockFallback is the default client-side block fallback function.
// It returns the block error directly.
func DefaultClientBlockFallback(ctx context.Context, req, rsp interface{}, blockErr *base.BlockError) error {
	return blockErr
}

func newServerOptions(opts []Option) *options {
	o := &options{
		resourceExtract:     DefaultServerResourceExtract,
		serverBlockFallback: DefaultServerBlockFallback,
	}
	o.Apply(opts)
	return o
}

func newClientOptions(opts []Option) *options {
	o := &options{
		resourceExtract:     DefaultClientResourceExtract,
		clientBlockFallback: DefaultClientBlockFallback,
	}
	o.Apply(opts)
	return o
}

// Apply applies the given options.
func (o *options) Apply(opts []Option) {
	for _, op := range opts {
		if op != nil {
			op(o)
		}
	}
}

// WithResourceExtract sets the resource extractor function.
// The function extracts resource name from context and request.
func WithResourceExtract(f func(ctx context.Context, req interface{}) string) Option {
	return func(o *options) {
		if f != nil {
			o.resourceExtract = f
		}
	}
}

// WithServerBlockFallback sets the server-side block fallback handler function.
// The function is called when a server request is blocked by Sentinel.
func WithServerBlockFallback(f func(ctx context.Context, req interface{}, blockErr *base.BlockError) (interface{}, error)) Option {
	return func(o *options) {
		if f != nil {
			o.serverBlockFallback = f
		}
	}
}

// WithClientBlockFallback sets the client-side block fallback handler function.
// The function is called when a client request is blocked by Sentinel.
func WithClientBlockFallback(f func(ctx context.Context, req, rsp interface{}, blockErr *base.BlockError) error) Option {
	return func(o *options) {
		if f != nil {
			o.clientBlockFallback = f
		}
	}
}
