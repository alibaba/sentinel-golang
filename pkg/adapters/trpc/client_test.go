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
	"errors"
	"testing"

	"github.com/alibaba/sentinel-golang/core/base"
	"github.com/alibaba/sentinel-golang/core/flow"
	"github.com/alibaba/sentinel-golang/core/stat"
	"github.com/alibaba/sentinel-golang/util"
	"github.com/stretchr/testify/assert"
	"trpc.group/trpc-go/trpc-go/codec"
)

func TestSentinelClientFilter(t *testing.T) {
	t.Cleanup(func() { _ = flow.ClearRules() })

	const errMsgFake = "fake error"
	clientFilter := SentinelClientFilter()
	handler := func(ctx context.Context, req, rsp interface{}) error {
		return errors.New(errMsgFake)
	}

	t.Run("success", func(t *testing.T) {
		ctx, msg := codec.WithNewMessage(context.Background())
		msg.WithCalleeServiceName("trpc.test.client.Service")
		msg.WithClientRPCName("/trpc.test.client.Service/Method")

		_, err := flow.LoadRules([]*flow.Rule{
			{
				Resource:               "trpc.test.client.Service:/trpc.test.client.Service/Method",
				Threshold:              1.0,
				TokenCalculateStrategy: flow.Direct,
				ControlBehavior:        flow.Reject,
			},
		})
		assert.Nil(t, err)
		err = clientFilter(ctx, nil, nil, handler)
		assert.EqualError(t, err, errMsgFake)
		// Test for recording the biz error.
		assert.True(t, util.Float64Equals(1.0, stat.GetResourceNode("trpc.test.client.Service:/trpc.test.client.Service/Method").GetQPS(base.MetricEventError)))

		t.Run("second fail", func(t *testing.T) {
			err := clientFilter(ctx, nil, nil, handler)
			assert.IsType(t, &base.BlockError{}, err)
		})
	})

	successHandler := func(ctx context.Context, req, rsp interface{}) error {
		return nil
	}
	t.Run("fail", func(t *testing.T) {
		ctx, msg := codec.WithNewMessage(context.Background())
		msg.WithCalleeServiceName("trpc.test.client.fail.Service")
		msg.WithClientRPCName("/trpc.test.client.fail.Service/Method")

		_, err := flow.LoadRules([]*flow.Rule{
			{
				Resource:               "trpc.test.client.fail.Service:/trpc.test.client.fail.Service/Method",
				Threshold:              0.0,
				TokenCalculateStrategy: flow.Direct,
				ControlBehavior:        flow.Reject,
			},
		})
		assert.Nil(t, err)
		err = clientFilter(ctx, nil, nil, successHandler)
		assert.IsType(t, &base.BlockError{}, err)
	})
}

func TestSentinelClientFilterWithBlockFallback(t *testing.T) {
	t.Cleanup(func() { _ = flow.ClearRules() })

	fallbackErr := errors.New("client fallback error")
	bf := func(ctx context.Context, req, rsp interface{}, blockErr *base.BlockError) error {
		if out, ok := rsp.(*string); ok {
			*out = "fallback-rsp"
		}
		return fallbackErr
	}
	clientFilter := SentinelClientFilter(WithClientBlockFallback(bf))

	ctx, msg := codec.WithNewMessage(context.Background())
	msg.WithCalleeServiceName("trpc.test.client.fallback.Service")
	msg.WithClientRPCName("/trpc.test.client.fallback.Service/Method")

	handler := func(ctx context.Context, req, rsp interface{}) error {
		return nil
	}

	_, err := flow.LoadRules([]*flow.Rule{
		{
			Resource:               "trpc.test.client.fallback.Service:/trpc.test.client.fallback.Service/Method",
			Threshold:              0.0,
			TokenCalculateStrategy: flow.Direct,
			ControlBehavior:        flow.Reject,
		},
	})
	assert.Nil(t, err)

	var rsp string
	err = clientFilter(ctx, nil, &rsp, handler)
	assert.Equal(t, fallbackErr, err)
	assert.Equal(t, "fallback-rsp", rsp)
}

func TestSentinelClientFilterWithResourceExtract(t *testing.T) {
	t.Cleanup(func() { _ = flow.ClearRules() })

	clientFilter := SentinelClientFilter(
		WithResourceExtract(func(ctx context.Context, req interface{}) string {
			return "custom-client-resource"
		}),
	)

	ctx, _ := codec.WithNewMessage(context.Background())
	handler := func(ctx context.Context, req, rsp interface{}) error {
		return nil
	}

	_, err := flow.LoadRules([]*flow.Rule{
		{
			Resource:               "custom-client-resource",
			Threshold:              0.0,
			TokenCalculateStrategy: flow.Direct,
			ControlBehavior:        flow.Reject,
		},
	})
	assert.Nil(t, err)
	err = clientFilter(ctx, nil, nil, handler)
	assert.IsType(t, &base.BlockError{}, err)
}

func TestSentinelClientFilterNilOptions(t *testing.T) {
	t.Cleanup(func() { _ = flow.ClearRules() })

	clientFilter := SentinelClientFilter(nil, WithResourceExtract(nil), WithClientBlockFallback(nil))
	handler := func(ctx context.Context, req, rsp interface{}) error {
		return nil
	}

	err := clientFilter(context.Background(), nil, nil, handler)
	assert.NoError(t, err)
}

func TestDefaultClientResourceExtract(t *testing.T) {
	t.Run("prefers client rpc name when both are set", func(t *testing.T) {
		ctx, msg := codec.WithNewMessage(context.Background())
		msg.WithCalleeServiceName("trpc.test.downstream")
		msg.WithServerRPCName("/trpc.test.upstream/ServerMethod")
		msg.WithClientRPCName("/trpc.test.downstream/ClientMethod")

		assert.Equal(t, "trpc.test.downstream:/trpc.test.downstream/ClientMethod", DefaultClientResourceExtract(ctx, nil))
	})

	t.Run("fallback to unknown when empty", func(t *testing.T) {
		assert.Equal(t, "unknown", DefaultClientResourceExtract(context.Background(), nil))
	})
}
