// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package platform

import (
	"hash/maphash"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mattermost/mattermost/server/public/model"
)

type webSocketRouterTestHandler struct {
	called  bool
	conn    *WebConn
	request *model.WebSocketRequest
}

func (h *webSocketRouterTestHandler) ServeWebSocket(conn *WebConn, request *model.WebSocketRequest) {
	h.called = true
	h.conn = conn
	h.request = request
}

func newWebSocketRouterTestConnection(authenticated bool) (*PlatformService, *Hub, *WebConn) {
	hub := &Hub{
		directMsg: make(chan *webConnDirectMessage, 1),
	}
	service := &PlatformService{
		hubs:     []*Hub{hub},
		hashSeed: maphash.MakeSeed(),
	}
	conn := &WebConn{Platform: service}
	conn.SetSessionToken("")

	if authenticated {
		conn.Suite = &mockSuite{}
		conn.SetSessionToken("test-session-token")
		conn.SetSession(&model.Session{})
		conn.SetSessionExpiresAt(model.GetMillis() + 60_000)
	}

	return service, hub, conn
}

func assertWebSocketRouterError(t *testing.T, hub *Hub, conn *WebConn, seq int64, errorID string) {
	t.Helper()

	select {
	case message := <-hub.directMsg:
		assert.Same(t, conn, message.conn)

		response, ok := message.msg.(*model.WebSocketResponse)
		if assert.True(t, ok) {
			assert.Equal(t, model.StatusFail, response.Status)
			assert.Equal(t, seq, response.SeqReply)
			if assert.NotNil(t, response.Error) {
				assert.Equal(t, errorID, response.Error.Id)
			}
		}
	default:
		assert.FailNow(t, "expected a WebSocket error response")
	}
}

func TestWebSocketRouterServeWebSocketRejectsEmptyAction(t *testing.T) {
	_, hub, conn := newWebSocketRouterTestConnection(true)
	router := &WebSocketRouter{handlers: make(map[string]webSocketHandler)}
	handler := &webSocketRouterTestHandler{}
	router.Handle("", handler)
	request := &model.WebSocketRequest{Seq: 1}

	router.ServeWebSocket(conn, request)

	assert.False(t, handler.called)
	assertWebSocketRouterError(t, hub, conn, request.Seq, "api.web_socket_router.no_action.app_error")
}

func TestWebSocketRouterServeWebSocketRejectsNonPositiveSequence(t *testing.T) {
	for _, testCase := range []struct {
		name string
		seq  int64
	}{
		{name: "zero", seq: 0},
		{name: "negative", seq: -1},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			_, hub, conn := newWebSocketRouterTestConnection(true)
			router := &WebSocketRouter{handlers: make(map[string]webSocketHandler)}
			handler := &webSocketRouterTestHandler{}
			router.Handle("test_action", handler)
			request := &model.WebSocketRequest{Seq: testCase.seq, Action: "test_action"}

			router.ServeWebSocket(conn, request)

			assert.False(t, handler.called)
			assertWebSocketRouterError(t, hub, conn, request.Seq, "api.web_socket_router.bad_seq.app_error")
		})
	}
}

func TestWebSocketRouterServeWebSocketRejectsUnauthenticatedRequest(t *testing.T) {
	_, hub, conn := newWebSocketRouterTestConnection(false)
	router := &WebSocketRouter{handlers: make(map[string]webSocketHandler)}
	handler := &webSocketRouterTestHandler{}
	router.Handle("protected_action", handler)
	request := &model.WebSocketRequest{Seq: 1, Action: "protected_action"}

	router.ServeWebSocket(conn, request)

	assert.False(t, handler.called)
	assertWebSocketRouterError(t, hub, conn, request.Seq, "api.web_socket_router.not_authenticated.app_error")
}

func TestWebSocketRouterServeWebSocketRejectsUnknownAction(t *testing.T) {
	_, hub, conn := newWebSocketRouterTestConnection(true)
	router := &WebSocketRouter{handlers: make(map[string]webSocketHandler)}
	request := &model.WebSocketRequest{Seq: 1, Action: "unknown_action"}

	router.ServeWebSocket(conn, request)

	assertWebSocketRouterError(t, hub, conn, request.Seq, "api.web_socket_router.bad_action.app_error")
}

func TestWebSocketRouterServeWebSocketForwardsAuthenticatedRequest(t *testing.T) {
	_, _, conn := newWebSocketRouterTestConnection(true)
	router := &WebSocketRouter{handlers: make(map[string]webSocketHandler)}
	handler := &webSocketRouterTestHandler{}
	router.Handle("test_action", handler)
	request := &model.WebSocketRequest{Seq: 1, Action: "test_action"}

	router.ServeWebSocket(conn, request)

	assert.True(t, handler.called)
	assert.Same(t, conn, handler.conn)
	assert.Same(t, request, handler.request)
}
