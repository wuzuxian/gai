package modelmanager

import (
	"fmt"
	"sync"
	"time"

	"github.com/cloudwego/eino/components/model"
)

// instanceCache 内存实例缓存: 以 providerID:modelID 为键, 按 LoadedModel.VersionAt
// (模型/提供商 update_time) 版本戳判断, 任一侧更新即触发实例重建 (需求文档 1.1)
type instanceCache struct {
	mu    sync.RWMutex
	items map[string]*cacheItem
}

type cacheItem struct {
	agenticModel model.AgenticModel
	versionAt    time.Time
}

func newInstanceCache() *instanceCache {
	return &instanceCache{items: map[string]*cacheItem{}}
}

func cacheKey(providerID, modelID uint64) string {
	return fmt.Sprintf("%d:%d", providerID, modelID)
}

// get 未命中或版本已过期返回 false
func (c *instanceCache) get(providerID, modelID uint64, versionAt time.Time) (model.AgenticModel, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	item, ok := c.items[cacheKey(providerID, modelID)]
	if !ok || item.versionAt != versionAt {
		return nil, false
	}
	return item.agenticModel, true
}

func (c *instanceCache) set(providerID, modelID uint64, versionAt time.Time, am model.AgenticModel) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[cacheKey(providerID, modelID)] = &cacheItem{agenticModel: am, versionAt: versionAt}
}

func (c *instanceCache) invalidate(providerID, modelID uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, cacheKey(providerID, modelID))
}

// invalidateProvider 模型组整体失效 (提供商配置变更时)
func (c *instanceCache) invalidateProvider(providerID uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	prefix := fmt.Sprintf("%d:", providerID)
	for key := range c.items {
		if len(key) > len(prefix) && key[:len(prefix)] == prefix {
			delete(c.items, key)
		}
	}
}
