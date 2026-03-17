package database

import (
	"redis-clone/internal/model"
	"sync"
)






type Data struct {
  memory map[string]string
  mu sync.RWMutex
}

func NewData() *Data {
	return &Data{
		memory: make(map[string]string),
	}
}


func (d *Data) Set(key string, data model.Data) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.memory[key] = data.Value
	return  nil
}


func (d *Data) Get(key string) (model.Data, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	val, ok := d.memory[key]
	return model.Data{Value: val}, ok
}

func (d *Data) Del(key string) error {
		d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.memory, key)
	return  nil
}