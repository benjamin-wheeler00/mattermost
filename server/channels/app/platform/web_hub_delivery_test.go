// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package platform

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/public/model"
)

// deliveryRecorderSpy collects the (marker, userID) pairs the hub hands to the recorder.
type deliveryRecorderSpy struct {
	calls []deliveryRecorderCall
}

type deliveryRecorderCall struct {
	marker *model.PostDeliveryMarker
	userID string
}

func (s *deliveryRecorderSpy) record(marker *model.PostDeliveryMarker, userID string) {
	s.calls = append(s.calls, deliveryRecorderCall{marker: marker, userID: userID})
}

// newDeliveryTestConn builds an authenticated WebConn with a send buffer of the given size,
// registered in connIndex.
func newDeliveryTestConn(t *testing.T, th *TestHelper, connIndex *hubConnectionIndex, userID string, sendBuffer int) *WebConn {
	t.Helper()

	wc := &WebConn{
		Platform: th.Service,
		Suite:    th.Suite,
		UserId:   userID,
		send:     make(chan model.WebSocketMessage, sendBuffer),
	}
	wc.SetConnectionID(model.NewId())
	wc.SetSession(&model.Session{UserId: userID})
	wc.Active.Store(true)
	wc.SetSessionExpiresAt(model.GetMillis() + 100000)
	require.NoError(t, connIndex.Add(wc))

	return wc
}

func TestHubBroadcastDelivery(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)

	marker := &model.PostDeliveryMarker{
		PostId:    model.NewId(),
		ChannelId: th.BasicChannel.Id,
		UserId:    th.BasicUser.Id,
	}

	// Addressed to the recipient directly, so ShouldSendEvent resolves without needing
	// channel membership plumbed into the index.
	newEvent := func() *model.WebSocketEvent {
		event := model.NewWebSocketEvent(model.WebsocketEventPosted, "", "", th.BasicUser2.Id, nil, "")
		event.Add("post", "{}")
		return event
	}

	t.Run("records when the event is enqueued", func(t *testing.T) {
		spy := &deliveryRecorderSpy{}
		th.Service.SetPostDeliveryRecorder(spy.record)
		t.Cleanup(func() { th.Service.SetPostDeliveryRecorder(nil) })

		connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
		wc := newDeliveryTestConn(t, th, connIndex, th.BasicUser2.Id, 1)

		hub := th.Service.GetHubForUserId(th.BasicUser2.Id)
		hub.broadcastToConn(connIndex, wc, newEvent(), marker, nil, nil)

		require.Len(t, spy.calls, 1)
		require.Equal(t, marker, spy.calls[0].marker)
		require.Equal(t, th.BasicUser2.Id, spy.calls[0].userID)
		require.Len(t, wc.send, 1)
	})

	t.Run("records nothing when the connection is not registered", func(t *testing.T) {
		spy := &deliveryRecorderSpy{}
		th.Service.SetPostDeliveryRecorder(spy.record)
		t.Cleanup(func() { th.Service.SetPostDeliveryRecorder(nil) })

		connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
		wc := newDeliveryTestConn(t, th, connIndex, th.BasicUser2.Id, 1)
		connIndex.Remove(wc)

		hub := th.Service.GetHubForUserId(th.BasicUser2.Id)
		hub.broadcastToConn(connIndex, wc, newEvent(), marker, nil, nil)

		require.Empty(t, spy.calls)
	})

	t.Run("records nothing when the send buffer is full", func(t *testing.T) {
		spy := &deliveryRecorderSpy{}
		th.Service.SetPostDeliveryRecorder(spy.record)
		t.Cleanup(func() { th.Service.SetPostDeliveryRecorder(nil) })

		connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
		// A zero-capacity buffer with no reader means the send always hits the default branch.
		wc := newDeliveryTestConn(t, th, connIndex, th.BasicUser2.Id, 0)

		hub := th.Service.GetHubForUserId(th.BasicUser2.Id)
		hub.broadcastToConn(connIndex, wc, newEvent(), marker, nil, nil)

		require.Empty(t, spy.calls)
	})

	t.Run("records nothing for the post's author", func(t *testing.T) {
		spy := &deliveryRecorderSpy{}
		th.Service.SetPostDeliveryRecorder(spy.record)
		t.Cleanup(func() { th.Service.SetPostDeliveryRecorder(nil) })

		connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
		// BasicUser wrote the post the marker describes.
		wc := newDeliveryTestConn(t, th, connIndex, th.BasicUser.Id, 1)

		authorEvent := model.NewWebSocketEvent(model.WebsocketEventPosted, "", "", th.BasicUser.Id, nil, "")
		authorEvent.Add("post", "{}")

		hub := th.Service.GetHubForUserId(th.BasicUser.Id)
		hub.broadcastToConn(connIndex, wc, authorEvent, marker, nil, nil)

		require.Empty(t, spy.calls, "the author's own post echo is not a delivery")
		require.Len(t, wc.send, 1, "the event still reaches the author")
	})

	t.Run("records nothing without a marker", func(t *testing.T) {
		spy := &deliveryRecorderSpy{}
		th.Service.SetPostDeliveryRecorder(spy.record)
		t.Cleanup(func() { th.Service.SetPostDeliveryRecorder(nil) })

		connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
		wc := newDeliveryTestConn(t, th, connIndex, th.BasicUser2.Id, 1)

		hub := th.Service.GetHubForUserId(th.BasicUser2.Id)
		hub.broadcastToConn(connIndex, wc, newEvent(), nil, nil, nil)

		require.Empty(t, spy.calls)
		require.Len(t, wc.send, 1)
	})

	t.Run("no recorder configured is a no-op", func(t *testing.T) {
		th.Service.SetPostDeliveryRecorder(nil)

		connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
		wc := newDeliveryTestConn(t, th, connIndex, th.BasicUser2.Id, 1)

		hub := th.Service.GetHubForUserId(th.BasicUser2.Id)
		require.NotPanics(t, func() {
			hub.broadcastToConn(connIndex, wc, newEvent(), marker, nil, nil)
		})
	})
}

func TestHubBroadcastChannelEventOnlyReachesChannelMembers(t *testing.T) {
	th := SetupWithStoreMock(t)
	th.Service.UpdateConfig(func(cfg *model.Config) {
		*cfg.ServiceSettings.EnableWebHubChannelIteration = false
	})

	connIndex := newHubConnectionIndex(1*time.Second, th.Service.Store, th.Service.logger, false)
	memberConn := newDeliveryTestConn(t, th, connIndex, "member-user", 1)
	memberConn.allChannelMembers = map[string]string{"channel-id": ""}
	memberConn.lastAllChannelMembersTime = model.GetMillis()
	nonMemberConn := newDeliveryTestConn(t, th, connIndex, "non-member-user", 1)
	nonMemberConn.allChannelMembers = map[string]string{}
	nonMemberConn.lastAllChannelMembersTime = model.GetMillis()
	event := model.NewWebSocketEvent(model.WebsocketEventPosted, "", "channel-id", "", nil, "")

	hub := &Hub{platform: th.Service}
	hub.broadcastToConn(connIndex, memberConn, event, nil, nil, nil)
	hub.broadcastToConn(connIndex, nonMemberConn, event, nil, nil, nil)

	require.Len(t, memberConn.send, 1, "channel members should receive the event")
	assert.Empty(t, nonMemberConn.send, "users outside the channel should not receive the event")
}
