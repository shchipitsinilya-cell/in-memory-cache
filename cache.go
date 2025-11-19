package cache

type Cache struct {
	cache map[string]interface{}
}

func New() Cache {
	return Cache{
		cache: make(map[string]interface{}),
	}
}

func (c *Cache) Set(key string, value interface{}) {
	c.cache[key] = value
}

func (c Cache) Get(key string) interface{} {
	el, ok := c.cache[key]
	if !ok {
		return "This value not in cache"
	}
	return el
}

func (c *Cache) Delete(key string) {
	delete(c.cache, key)
}
