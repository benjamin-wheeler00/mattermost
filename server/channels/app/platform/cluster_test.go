// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package platform

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/v8/channels/testlib"
)

type testWebSocketEventBroker struct {
	events []*model.WebSocketEvent
	err    error
}

func (b *testWebSocketEventBroker) Publish(event *model.WebSocketEvent) error {
	b.events = append(b.events, event)
	return b.err
}

func newTestWebSocketEventPublisher() (*PlatformService, *Hub) {
	service := &PlatformService{}
	hub := &Hub{
		platform:  service,
		broadcast: make(chan *model.WebSocketEvent, 1),
	}
	service.hubs = []*Hub{hub}
	return service, hub
}

func TestPlatformServicePublishRoutesChannelScopedEventThroughBroker(t *testing.T) {
	service, hub := newTestWebSocketEventPublisher()
	broker := &testWebSocketEventBroker{}
	service.SetWebSocketEventBroker(broker)

	event := model.NewWebSocketEvent(model.WebsocketEventPosted, "", "channel-id", "", nil, "")
	service.Publish(event)

	require.Len(t, broker.events, 1)
	assert.Same(t, event, broker.events[0])
	assert.Equal(t, "channel-id", broker.events[0].GetBroadcast().ChannelId)

	select {
	case localEvent := <-hub.broadcast:
		assert.Same(t, event, localEvent)
	default:
		require.FailNow(t, "expected local hub delivery")
	}
}

func TestPlatformServicePublishPreservesLocalDeliveryWhenBrokerFails(t *testing.T) {
	service, hub := newTestWebSocketEventPublisher()
	broker := &testWebSocketEventBroker{err: errors.New("broker unavailable")}
	service.SetWebSocketEventBroker(broker)

	event := model.NewWebSocketEvent(model.WebsocketEventPosted, "", "channel-id", "", nil, "")
	service.Publish(event)

	require.Len(t, broker.events, 1)
	select {
	case localEvent := <-hub.broadcast:
		assert.Same(t, event, localEvent)
	default:
		require.FailNow(t, "expected local delivery despite broker failure")
	}
}

func TestClusterWebSocketEventBrokerPreservesReliabilityAndChannelScope(t *testing.T) {
	cluster := &testlib.FakeClusterInterface{}
	service := &PlatformService{clusterIFace: cluster}
	broker := clusterWebSocketEventBroker{platform: service}

	for _, testCase := range []struct {
		name         string
		eventType    model.WebsocketEventType
		reliable     bool
		wantSendType string
	}{
		{
			name:         "posted events use reliable delivery",
			eventType:    model.WebsocketEventPosted,
			wantSendType: model.ClusterSendReliable,
		},
		{
			name:         "other events use best effort by default",
			eventType:    "custom_event",
			wantSendType: model.ClusterSendBestEffort,
		},
		{
			name:         "explicitly reliable events use reliable delivery",
			eventType:    "custom_event",
			reliable:     true,
			wantSendType: model.ClusterSendReliable,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			cluster.ClearMessages()
			event := model.NewWebSocketEvent(testCase.eventType, "", "channel-id", "", nil, "")
			event.GetBroadcast().ReliableClusterSend = testCase.reliable

			require.NoError(t, broker.Publish(event))

			messages := cluster.GetMessages()
			require.Len(t, messages, 1)
			assert.Equal(t, testCase.wantSendType, messages[0].SendType)

			publishedEvent, err := model.WebSocketEventFromJSON(bytes.NewReader(messages[0].Data))
			require.NoError(t, err)
			assert.Equal(t, "channel-id", publishedEvent.GetBroadcast().ChannelId)
		})
	}
}

func TestIsLeader(t *testing.T) {
	mainHelper.Parallel(t)

	t.Run("no license returns true", func(t *testing.T) {
		th := Setup(t)
		th.Service.SetLicense(nil)

		assert.True(t, th.Service.IsLeader())
	})

	t.Run("license with cluster enabled and cluster interface returns cluster leader", func(t *testing.T) {
		fakeCluster := &testlib.FakeClusterInterface{}
		th := SetupWithCluster(t, fakeCluster)
		th.Service.UpdateConfig(func(cfg *model.Config) {
			*cfg.ClusterSettings.Enable = true
		})

		// This is the only case where IsLeader returns false because it's the only case where we actually call
		// FakeClusterInterface.IsLeader() which returns false
		assert.False(t, th.Service.IsLeader())
	})

	t.Run("license without cluster feature but cluster enabled returns true", func(t *testing.T) {
		fakeCluster := &testlib.FakeClusterInterface{}
		th := SetupWithCluster(t, fakeCluster)

		// Set a license without the Cluster feature (like an Entry license)
		license := model.NewTestLicenseWithFalseDefaults("cluster")
		th.Service.SetLicense(license)
		th.Service.UpdateConfig(func(cfg *model.Config) {
			*cfg.ClusterSettings.Enable = true
		})

		// Even though ClusterSettings.Enable is true and clusterIFace is set, the license doesn't support clustering,
		// so this node should be leader
		assert.True(t, th.Service.IsLeader())
	})

	t.Run("cluster settings disabled returns true", func(t *testing.T) {
		fakeCluster := &testlib.FakeClusterInterface{}
		th := SetupWithCluster(t, fakeCluster)
		th.Service.UpdateConfig(func(cfg *model.Config) {
			*cfg.ClusterSettings.Enable = false
		})

		assert.True(t, th.Service.IsLeader())
	})
}
