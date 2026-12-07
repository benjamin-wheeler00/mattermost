// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package localcachelayer

import (
	"errors"
	"fmt"
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest/mock"
	"github.com/mattermost/mattermost/server/public/shared/mlog"
	"github.com/mattermost/mattermost/server/public/shared/request"
	"github.com/mattermost/mattermost/server/v8/channels/store/storetest"
	"github.com/mattermost/mattermost/server/v8/channels/store/storetest/mocks"
	"github.com/mattermost/mattermost/server/v8/platform/services/cache"
	cmocks "github.com/mattermost/mattermost/server/v8/platform/services/cache/mocks"
)

func TestChannelStore(t *testing.T) {
	StoreTestWithSqlStore(t, storetest.TestReactionStore)
}

func TestChannelStoreChannelMemberCountsCache(t *testing.T) {
	countResult := int64(10)
	logger := mlog.CreateConsoleTestLogger(t)

	t.Run("first call not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		count, err := cachedStore.Channel().GetMemberCount("id", true)
		require.NoError(t, err)
		assert.Equal(t, count, countResult)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 1)
		count, err = cachedStore.Channel().GetMemberCount("id", true)
		require.NoError(t, err)
		assert.Equal(t, count, countResult)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 1)
	})

	t.Run("first call not cached, second force not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetMemberCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 1)
		cachedStore.Channel().GetMemberCount("id", false)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 2)
	})

	t.Run("first call force not cached, second not cached, third cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetMemberCount("id", false)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 1)
		cachedStore.Channel().GetMemberCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 2)
		cachedStore.Channel().GetMemberCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 2)
	})

	t.Run("first call with GetMemberCountFromCache not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		count := cachedStore.Channel().GetMemberCountFromCache("id")
		assert.Equal(t, count, countResult)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 1)
		count = cachedStore.Channel().GetMemberCountFromCache("id")
		assert.Equal(t, count, countResult)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 1)
	})

	t.Run("first call not cached, clear cache, second call not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetMemberCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 1)
		cachedStore.Channel().ClearCaches()
		cachedStore.Channel().GetMemberCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 2)
	})

	t.Run("first call not cached, invalidate cache, second call not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetMemberCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 1)
		cachedStore.Channel().InvalidateMemberCount("id")
		cachedStore.Channel().GetMemberCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMemberCount", 2)
	})
}

func TestChannelStoreChannelsMemberCountCache(t *testing.T) {
	channelsCountResult := map[string]int64{
		"channel1": 10,
		"channel2": 20,
	}
	logger := mlog.CreateConsoleTestLogger(t)

	t.Run("first call not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		channelsCount, err := cachedStore.Channel().GetChannelsMemberCount([]string{"channel1", "channel2"})
		require.NoError(t, err)
		assert.Equal(t, channelsCount, channelsCountResult)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetChannelsMemberCount", 1)
		channelsCount, err = cachedStore.Channel().GetChannelsMemberCount([]string{"channel1", "channel2"})
		require.NoError(t, err)
		assert.Equal(t, channelsCount, channelsCountResult)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetChannelsMemberCount", 1)
	})

	t.Run("first call not cached, invalidate cache, second call not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetChannelsMemberCount([]string{"channel1", "channel2"})
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetChannelsMemberCount", 1)
		cachedStore.Channel().InvalidateMemberCount("channel1")
		cachedStore.Channel().InvalidateMemberCount("channel2")
		cachedStore.Channel().GetChannelsMemberCount([]string{"channel1", "channel2"})
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetChannelsMemberCount", 2)
	})
}

func TestChannelStoreChannelPinnedPostsCountsCache(t *testing.T) {
	countResult := int64(10)
	logger := mlog.CreateConsoleTestLogger(t)

	t.Run("first call not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		count, err := cachedStore.Channel().GetPinnedPostCount("id", true)
		require.NoError(t, err)
		assert.Equal(t, count, countResult)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetPinnedPostCount", 1)
		count, err = cachedStore.Channel().GetPinnedPostCount("id", true)
		require.NoError(t, err)
		assert.Equal(t, count, countResult)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetPinnedPostCount", 1)
	})

	t.Run("first call not cached, second force not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetPinnedPostCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetPinnedPostCount", 1)
		cachedStore.Channel().GetPinnedPostCount("id", false)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetPinnedPostCount", 2)
	})

	t.Run("first call force not cached, second not cached, third cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetPinnedPostCount("id", false)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetPinnedPostCount", 1)
		cachedStore.Channel().GetPinnedPostCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetPinnedPostCount", 2)
		cachedStore.Channel().GetPinnedPostCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetPinnedPostCount", 2)
	})

	t.Run("first call not cached, clear cache, second call not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetPinnedPostCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetPinnedPostCount", 1)
		cachedStore.Channel().ClearCaches()
		cachedStore.Channel().GetPinnedPostCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetPinnedPostCount", 2)
	})

	t.Run("first call not cached, invalidate cache, second call not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetPinnedPostCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetPinnedPostCount", 1)
		cachedStore.Channel().InvalidatePinnedPostCount("id")
		cachedStore.Channel().GetPinnedPostCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetPinnedPostCount", 2)
	})
}

func TestChannelStoreGuestCountCache(t *testing.T) {
	countResult := int64(12)
	logger := mlog.CreateConsoleTestLogger(t)

	t.Run("first call not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		count, err := cachedStore.Channel().GetGuestCount("id", true)
		require.NoError(t, err)
		assert.Equal(t, count, countResult)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetGuestCount", 1)
		count, err = cachedStore.Channel().GetGuestCount("id", true)
		require.NoError(t, err)
		assert.Equal(t, count, countResult)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetGuestCount", 1)
	})

	t.Run("first call not cached, second force not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetGuestCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetGuestCount", 1)
		cachedStore.Channel().GetGuestCount("id", false)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetGuestCount", 2)
	})

	t.Run("first call force not cached, second not cached, third cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetGuestCount("id", false)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetGuestCount", 1)
		cachedStore.Channel().GetGuestCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetGuestCount", 2)
		cachedStore.Channel().GetGuestCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetGuestCount", 2)
	})

	t.Run("first call not cached, clear cache, second call not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetGuestCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetGuestCount", 1)
		cachedStore.Channel().ClearCaches()
		cachedStore.Channel().GetGuestCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetGuestCount", 2)
	})

	t.Run("first call not cached, invalidate cache, second call not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().GetGuestCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetGuestCount", 1)
		cachedStore.Channel().InvalidateGuestCount("id")
		cachedStore.Channel().GetGuestCount("id", true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetGuestCount", 2)
	})
}

func TestChannelStoreChannel(t *testing.T) {
	channelId := "channel1"
	fakeChannel := model.Channel{Id: channelId, Name: "channel1-name"}
	logger := mlog.CreateConsoleTestLogger(t)

	t.Run("first call by id not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		channel, err := cachedStore.Channel().Get(channelId, true)
		require.NoError(t, err)
		assert.Equal(t, channel, &fakeChannel)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 1)
		channel, err = cachedStore.Channel().Get(channelId, true)
		require.NoError(t, err)
		assert.Equal(t, channel, &fakeChannel)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 1)
	})

	t.Run("first call not cached, second force no cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().Get(channelId, true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 1)
		cachedStore.Channel().Get(channelId, false)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 2)
	})

	t.Run("first call force no cached, second not cached, third cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)
		cachedStore.Channel().Get(channelId, false)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 1)
		cachedStore.Channel().Get(channelId, true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 2)
		cachedStore.Channel().Get(channelId, true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 2)
	})

	t.Run("first call not cached, clear cache, second call not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		cachedStore.Channel().Get(channelId, true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 1)
		cachedStore.Channel().ClearCaches()
		cachedStore.Channel().Get(channelId, true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 2)
	})

	t.Run("first call not cached, invalidate cache, second call not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)
		cachedStore.Channel().Get(channelId, true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 1)
		cachedStore.Channel().InvalidateChannel(channelId)
		cachedStore.Channel().Get(channelId, true)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 2)
	})
}

func TestChannelStoreSavePopulatesCache(t *testing.T) {
	channelId := "channel1"
	fakeChannel := model.Channel{Id: channelId, Name: "channel1-name"}
	logger := mlog.CreateConsoleTestLogger(t)

	t.Run("save populates cache so subsequent get does not hit store", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		_, err = cachedStore.Channel().Save(request.TestContext(t), &fakeChannel, int64(0))
		require.NoError(t, err)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Save", 1)

		// Get should be served from cache without hitting the underlying store
		channel, err := cachedStore.Channel().Get(channelId, true)
		require.NoError(t, err)
		assert.Equal(t, &fakeChannel, channel)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 0)
	})

	t.Run("save populates cache, invalidate removes it, get hits store", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		_, err = cachedStore.Channel().Save(request.TestContext(t), &fakeChannel, int64(0))
		require.NoError(t, err)

		cachedStore.Channel().InvalidateChannel(channelId)

		_, err = cachedStore.Channel().Get(channelId, true)
		require.NoError(t, err)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 1)
	})
}

func TestChannelStoreUpdateInvalidatesCache(t *testing.T) {
	channelId := "channel1"
	fakeChannel := model.Channel{Id: channelId, Name: "channel1-name"}
	logger := mlog.CreateConsoleTestLogger(t)

	t.Run("update after save invalidates cache, get hits store", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		// Save populates cache
		_, err = cachedStore.Channel().Save(request.TestContext(t), &fakeChannel, int64(0))
		require.NoError(t, err)

		// Update invalidates cache
		_, err = cachedStore.Channel().Update(request.TestContext(t), &fakeChannel)
		require.NoError(t, err)

		// Get should miss cache and hit the store
		_, err = cachedStore.Channel().Get(channelId, true)
		require.NoError(t, err)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 1)
	})

	t.Run("update after get invalidates cache, next get hits store", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		// First Get populates cache
		_, err = cachedStore.Channel().Get(channelId, true)
		require.NoError(t, err)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 1)

		// Update invalidates cache
		_, err = cachedStore.Channel().Update(request.TestContext(t), &fakeChannel)
		require.NoError(t, err)

		// Second Get should miss cache and hit the store again
		_, err = cachedStore.Channel().Get(channelId, true)
		require.NoError(t, err)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "Get", 2)
	})
}

func TestChannelStoreGetManyCache(t *testing.T) {
	logger := mlog.CreateConsoleTestLogger(t)

	t.Run("first call not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		fakeChannel := model.Channel{Id: "channel1", Name: "channel1-name"}
		fakeChannel2 := model.Channel{Id: "channel2", Name: "channel2-name"}
		channels, err := cachedStore.Channel().GetMany([]string{fakeChannel.Id}, true)
		require.NoError(t, err)
		assert.ElementsMatch(t, model.ChannelList{&fakeChannel}, channels)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMany", 1)

		channels, err = cachedStore.Channel().GetMany([]string{fakeChannel.Id}, true)
		require.NoError(t, err)
		assert.ElementsMatch(t, model.ChannelList{&fakeChannel}, channels)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMany", 1)

		channels, err = cachedStore.Channel().GetMany([]string{fakeChannel.Id, fakeChannel2.Id}, true)
		require.NoError(t, err)
		assert.ElementsMatch(t, model.ChannelList{&fakeChannel, &fakeChannel2}, channels)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMany", 2)
	})

	t.Run("passing allowCache=false should bypass cache", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		fakeChannel := model.Channel{Id: "channel1", Name: "channel1-name"}
		channels, err := cachedStore.Channel().GetMany([]string{fakeChannel.Id}, false)
		require.NoError(t, err)
		assert.ElementsMatch(t, model.ChannelList{&fakeChannel}, channels)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetMany", 1)
	})
}

func TestChannelStoreGetByNamesCache(t *testing.T) {
	logger := mlog.CreateConsoleTestLogger(t)

	t.Run("first call not cached, second cached and returning same data", func(t *testing.T) {
		mockStore := getMockStore(t)
		mockCacheProvider := getMockCacheProvider()
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
		require.NoError(t, err)

		fakeChannel := model.Channel{Id: "channel1", Name: "channel1-name"}
		fakeChannel2 := model.Channel{Id: "channel2", Name: "channel2-name"}
		channels, err := cachedStore.Channel().GetByNames("team1", []string{fakeChannel.Name}, true)
		require.NoError(t, err)
		assert.ElementsMatch(t, []*model.Channel{&fakeChannel}, channels)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetByNames", 1)

		channels, err = cachedStore.Channel().GetByNames("team1", []string{fakeChannel.Name}, true)
		require.NoError(t, err)
		assert.ElementsMatch(t, []*model.Channel{&fakeChannel}, channels)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetByNames", 1)

		channels, err = cachedStore.Channel().GetByNames("team1", []string{fakeChannel.Name, fakeChannel2.Name}, true)
		require.NoError(t, err)
		assert.ElementsMatch(t, []*model.Channel{&fakeChannel, &fakeChannel2}, channels)
		mockStore.Channel().(*mocks.ChannelStore).AssertNumberOfCalls(t, "GetByNames", 2)
	})
}

func TestChannelStoreGetAllChannelMembersForUser(t *testing.T) {
	logger := mlog.CreateConsoleTestLogger(t)

	mockStore := getMockStore(t)
	mockCacheProvider := getMockCacheProvider()
	cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, mockCacheProvider, logger)
	require.NoError(t, err)

	cmock := cmocks.NewCache(t)
	cmock.On("Get", "u1", mock.AnythingOfType("*model.StringMap")).Return(nil)

	cachedStore.channel.rootStore.channelMembersForUserCache = cmock

	_, err = cachedStore.Channel().GetAllChannelMembersForUser(request.TestContext(t), "u1", true, false)
	require.NoError(t, err)
}

func TestChannelStoreMembershipCacheReads(t *testing.T) {
	for _, includeDeleted := range []bool{false, true} {
		t.Run(fmt.Sprintf("includeDeleted=%t", includeDeleted), func(t *testing.T) {
			mockStore := getMockStore(t)
			cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, getMockCacheProvider(), mlog.CreateConsoleTestLogger(t))
			require.NoError(t, err)
			channelStore := &mocks.ChannelStore{}
			cachedStore.channel.ChannelStore = channelStore
			rctx := request.TestContext(t)
			want := map[string]string{"channel1": "channel_user"}
			channelStore.On("GetAllChannelMembersForUser", rctx, "user1", true, includeDeleted).Return(maps.Clone(want), nil).Once()

			got, err := cachedStore.Channel().GetAllChannelMembersForUser(rctx, "user1", true, includeDeleted)
			require.NoError(t, err)
			require.Equal(t, want, got)
			// Mutating a returned map must not modify the cached memberships.
			got["channel1"] = "channel_admin"
			got, err = cachedStore.Channel().GetAllChannelMembersForUser(rctx, "user1", true, includeDeleted)
			require.NoError(t, err)
			require.Equal(t, want, got)

			fresh := map[string]string{"channel2": "channel_user"}
			channelStore.On("GetAllChannelMembersForUser", rctx, "user1", false, includeDeleted).Return(fresh, nil).Once()
			got, err = cachedStore.Channel().GetAllChannelMembersForUser(rctx, "user1", false, includeDeleted)
			require.NoError(t, err)
			require.Equal(t, fresh, got)
			got, err = cachedStore.Channel().GetAllChannelMembersForUser(rctx, "user1", true, includeDeleted)
			require.NoError(t, err)
			require.Equal(t, want, got)
			channelStore.AssertExpectations(t)
		})
	}
}

func TestChannelStoreMembershipCacheVariants(t *testing.T) {
	mockStore := getMockStore(t)
	cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, getMockCacheProvider(), mlog.CreateConsoleTestLogger(t))
	require.NoError(t, err)
	channelStore := &mocks.ChannelStore{}
	cachedStore.channel.ChannelStore = channelStore
	rctx := request.TestContext(t)
	active := map[string]string{"active": "channel_user"}
	all := map[string]string{"active": "channel_user", "archived": "channel_admin"}
	channelStore.On("GetAllChannelMembersForUser", rctx, "user1", true, false).Return(active, nil).Once()
	channelStore.On("GetAllChannelMembersForUser", rctx, "user1", true, true).Return(all, nil).Once()
	for i := 0; i < 2; i++ {
		got, err := cachedStore.Channel().GetAllChannelMembersForUser(rctx, "user1", true, false)
		require.NoError(t, err)
		require.Equal(t, active, got)
		got, err = cachedStore.Channel().GetAllChannelMembersForUser(rctx, "user1", true, true)
		require.NoError(t, err)
		require.Equal(t, all, got)
	}
	channelStore.AssertExpectations(t)
}

func TestChannelStoreMembershipCacheErrors(t *testing.T) {
	t.Run("database errors are not cached", func(t *testing.T) {
		mockStore := getMockStore(t)
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, getMockCacheProvider(), mlog.CreateConsoleTestLogger(t))
		require.NoError(t, err)
		channelStore := &mocks.ChannelStore{}
		cachedStore.channel.ChannelStore = channelStore
		rctx := request.TestContext(t)
		dbErr := errors.New("database unavailable")
		channelStore.On("GetAllChannelMembersForUser", rctx, "user1", true, false).Return(nil, dbErr).Once()
		channelStore.On("GetAllChannelMembersForUser", rctx, "user1", true, false).Return(map[string]string{}, nil).Once()
		_, err = cachedStore.Channel().GetAllChannelMembersForUser(rctx, "user1", true, false)
		require.ErrorIs(t, err, dbErr)
		// An empty membership result is valid and should be cached.
		for i := 0; i < 2; i++ {
			got, err := cachedStore.Channel().GetAllChannelMembersForUser(rctx, "user1", true, false)
			require.NoError(t, err)
			require.Empty(t, got)
		}
		channelStore.AssertExpectations(t)
	})

	t.Run("cache errors fall back to database", func(t *testing.T) {
		mockStore := getMockStore(t)
		cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, getMockCacheProvider(), mlog.CreateConsoleTestLogger(t))
		require.NoError(t, err)
		channelStore := &mocks.ChannelStore{}
		cachedStore.channel.ChannelStore = channelStore
		rctx := request.TestContext(t)
		want := map[string]string{"channel1": "channel_user"}
		channelStore.On("GetAllChannelMembersForUser", rctx, "user1", true, false).Return(want, nil).Once()
		cacheMock := cmocks.NewCache(t)
		cacheMock.On("Get", "user1", mock.Anything).Return(errors.New("redis unavailable"))
		cacheMock.On("SetWithDefaultExpiry", "user1", want).Return(errors.New("redis unavailable"))
		cacheMock.On("Name").Return("ChannelMembersForUser")
		cachedStore.channel.rootStore.channelMembersForUserCache = cacheMock
		got, err := cachedStore.Channel().GetAllChannelMembersForUser(rctx, "user1", true, false)
		require.NoError(t, err)
		require.Equal(t, want, got)
		channelStore.AssertExpectations(t)
	})
}

func TestChannelStoreMembershipCacheInvalidation(t *testing.T) {
	for _, operation := range []string{
		"SaveMember", "SaveMultipleMembers", "UpdateMember", "UpdateMultipleMembers",
		"RemoveMember", "RemoveMembers", "UpdateMembersRole",
		"PermanentDeleteMembersByUser", "PermanentDeleteMembersByChannel", "RemoveAllDeactivatedMembers",
	} {
		for _, fail := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/fail=%t", operation, fail), func(t *testing.T) {
				mockStore := getMockStore(t)
				cachedStore, err := NewLocalCacheLayer(mockStore, nil, nil, getMockCacheProvider(), mlog.CreateConsoleTestLogger(t))
				require.NoError(t, err)
				channelStore := &mocks.ChannelStore{}
				cachedStore.channel.ChannelStore = channelStore
				rctx := request.TestContext(t)
				members := []*model.ChannelMember{{ChannelId: "channel1", UserId: "user1"}, {ChannelId: "channel1", UserId: "user2"}}
				userIds := []string{"user1", "user2"}
				// Seed both variants and an unrelated user's entry.
				for _, userId := range []string{"user1", "user2", "unrelated"} {
					for _, suffix := range []string{"", "_deleted"} {
						require.NoError(t, cachedStore.channelMembersForUserCache.SetWithDefaultExpiry(userId+suffix, model.StringMap{"channel1": "channel_user"}))
					}
				}
				var writeErr error
				if fail {
					writeErr = errors.New("write failed")
				}
				switch operation {
				case "SaveMember", "UpdateMember":
					channelStore.On(operation, rctx, members[0]).Return(members[0], writeErr).Once()
					if operation == "SaveMember" {
						_, err = cachedStore.Channel().SaveMember(rctx, members[0])
					} else {
						_, err = cachedStore.Channel().UpdateMember(rctx, members[0])
					}
				case "SaveMultipleMembers", "UpdateMultipleMembers":
					channelStore.On(operation, members).Return(members, writeErr).Once()
					if operation == "SaveMultipleMembers" {
						_, err = cachedStore.Channel().SaveMultipleMembers(members)
					} else {
						_, err = cachedStore.Channel().UpdateMultipleMembers(members)
					}
				case "RemoveMember":
					channelStore.On(operation, rctx, "channel1", "user1").Return(writeErr).Once()
					err = cachedStore.Channel().RemoveMember(rctx, "channel1", "user1")
				case "RemoveMembers":
					channelStore.On(operation, rctx, "channel1", userIds).Return(writeErr).Once()
					err = cachedStore.Channel().RemoveMembers(rctx, "channel1", userIds)
				case "UpdateMembersRole":
					channelStore.On(operation, "channel1", []string{"user1"}).Return(members, writeErr).Once()
					_, err = cachedStore.Channel().UpdateMembersRole("channel1", []string{"user1"})
				case "PermanentDeleteMembersByUser":
					channelStore.On(operation, rctx, "user1").Return(writeErr).Once()
					err = cachedStore.Channel().PermanentDeleteMembersByUser(rctx, "user1")
				case "PermanentDeleteMembersByChannel":
					channelStore.On(operation, rctx, "channel1").Return(writeErr).Once()
					err = cachedStore.Channel().PermanentDeleteMembersByChannel(rctx, "channel1")
				case "RemoveAllDeactivatedMembers":
					channelStore.On(operation, rctx, "channel1").Return(writeErr).Once()
					err = cachedStore.Channel().RemoveAllDeactivatedMembers(rctx, "channel1")
				}
				if fail {
					require.ErrorIs(t, err, writeErr)
				} else {
					require.NoError(t, err)
				}
				bulk := operation == "SaveMultipleMembers" || operation == "UpdateMultipleMembers" ||
					operation == "RemoveMembers" || operation == "UpdateMembersRole"
				purge := operation == "PermanentDeleteMembersByChannel" || operation == "RemoveAllDeactivatedMembers"
				for _, userId := range []string{"user1", "user2", "unrelated"} {
					affected := userId == "user1" || (userId == "user2" && bulk) || purge
					for _, suffix := range []string{"", "_deleted"} {
						var got model.StringMap
						err := cachedStore.channelMembersForUserCache.Get(userId+suffix, &got)
						if !fail && affected {
							require.ErrorIs(t, err, cache.ErrKeyNotFound)
						} else {
							require.NoError(t, err)
							require.Equal(t, model.StringMap{"channel1": "channel_user"}, got)
						}
					}
				}
				if !fail {
					// A read after invalidation must fetch and cache the updated roles.
					fresh := map[string]string{"channel2": "channel_admin"}
					for _, includeDeleted := range []bool{false, true} {
						channelStore.On("GetAllChannelMembersForUser", rctx, "user1", true, includeDeleted).Return(fresh, nil).Once()
						for i := 0; i < 2; i++ {
							got, err := cachedStore.Channel().GetAllChannelMembersForUser(rctx, "user1", true, includeDeleted)
							require.NoError(t, err)
							require.Equal(t, fresh, got)
						}
					}
				}
				channelStore.AssertExpectations(t)
			})
		}
	}
}
