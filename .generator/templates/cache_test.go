/*
Copyright 2026 Okta, Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package okta4aa

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func Test_Create_Cache_Key(t *testing.T) {
	var buff io.ReadWriter
	request, _ := http.NewRequest("GET", "https://example.com/sample/cache-key/test+test@test."+"com?with=a&query=string", buff)
	cacheKey := CreateCacheKey(request)
	assert.Equal(t, "https://example.com/sample/cache-key/test+test@test.com?with=a&query=string", cacheKey, "The cache key was not created correctly.")
}

func Test_Item_Stored_Successful(t *testing.T) {
	var buff io.ReadWriter
	url := "https://example.com/sample/cache-key/"
	request, _ := http.NewRequest("GET", url, buff)
	cacheKey := CreateCacheKey(request)
	myCache := NewGoCache(30, 30)
	found := myCache.Has(cacheKey)
	assert.False(t, found, "item already existed in cache")
	toCache := "test Item"
	record := httptest.NewRecorder()
	record.WriteString(toCache)
	result := record.Result()
	myCache.Set(cacheKey, result)
	found = myCache.Has(cacheKey)
	assert.True(t, found, "item does not exist in cache")
	pulledFromCache := myCache.Get(cacheKey)
	assert.NotEqual(t, result, pulledFromCache, "Item pulled from cache was not a copy")
	cachedBody, _ := io.ReadAll(pulledFromCache.Body)
	assert.Equal(t, toCache, string(cachedBody), "Item pulled from cache was not correct")
}

func Test_Item_Delete_Successful(t *testing.T) {
	var buff io.ReadWriter
	url := "https://example.com/sample/cache-key/delete"
	request, _ := http.NewRequest("GET", url, buff)
	cacheKey := CreateCacheKey(request)
	myCache := NewGoCache(30, 30)
	record := httptest.NewRecorder()
	record.WriteString("test Item")
	result := record.Result()
	myCache.Set(cacheKey, result)
	found := myCache.Has(cacheKey)
	assert.True(t, found, "item does not exist in cache")
	myCache.Delete(cacheKey)
	found = myCache.Has(cacheKey)
	assert.False(t, found, "item was not deleted from cache")
}

func Test_Cache_Cleared_Successful(t *testing.T) {
	var buff io.ReadWriter
	url := "https://example.com/sample/cache-key/clear"
	request, _ := http.NewRequest("GET", url, buff)
	cacheKey := CreateCacheKey(request)
	myCache := NewGoCache(30, 30)
	record := httptest.NewRecorder()
	record.WriteString("test Item")
	result := record.Result()
	myCache.Set(cacheKey, result)
	found := myCache.Has(cacheKey)
	assert.True(t, found, "item does not exist in cache")
	myCache.Clear()
	found = myCache.Has(cacheKey)
	assert.False(t, found, "cache was not cleared")
}

func TestNewGoCacheDefaultsUnsetTtl(t *testing.T) {
	for _, ttl := range []int32{0, -1} {
		c := NewGoCache(ttl, ttl)
		assert.Equal(t, time.Duration(DefaultCacheTtl)*time.Second, c.ttl)
		assert.Equal(t, time.Duration(DefaultCacheTti)*time.Second, c.tti)

		c.SetString("k", "v")
		_, exp, found := c.rootLibrary.GetWithExpiration("k")
		assert.True(t, found)
		assert.False(t, exp.IsZero(), "entry must expire when TTL is not set")
	}
}

func TestNewGoCacheKeepsConfiguredTtl(t *testing.T) {
	c := NewGoCache(30, 60)
	assert.Equal(t, 30*time.Second, c.ttl)
	assert.Equal(t, 60*time.Second, c.tti)
}
