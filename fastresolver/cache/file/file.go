package file

import (
	"bytes"
	"encoding/gob"
	"sync"
	"time"

	"github.com/lixiangzhong/fastdialer/fastresolver/cache"
	"github.com/miekg/dns"
	"go.etcd.io/bbolt"

	gocache "github.com/patrickmn/go-cache"
)

var _ cache.Cache = (*File)(nil)

func New(filename string) (*File, error) {

	db, err := bbolt.Open(filename, 0666, nil)
	if err != nil {
		return nil, err
	}
	f := &File{
		store:   gocache.New(time.Minute, time.Minute),
		backend: db,
		dirty:   new(sync.Map),
	}
	return f, nil
}

type File struct {
	rw      sync.RWMutex
	flushAt int64
	store   *gocache.Cache
	dirty   *sync.Map
	backend *bbolt.DB
}

// Get implements cache.Cache
func (f *File) Get(key string) (*dns.Msg, bool) {
	v, ok := f.store.Get(key)
	if !ok {
		return nil, false
	}
	b, ok := v.([]byte)
	if !ok {
		b, ok = bboltGet(f.backend, key)
		if !ok {
			return nil, false
		}
	}
	m := new(dns.Msg)
	err := m.Unpack(b)
	if err != nil {
		return nil, false
	}
	return m, true
}

// Set implements cache.Cache
func (f *File) Set(key string, val *dns.Msg) {
	b, err := val.Pack()
	if err != nil {
		return
	}
	var ttl uint32
	for _, v := range val.Answer {
		ttl = v.Header().Ttl
		break
	}
	if ttl < 60 {
		ttl = 60
	}
	f.store.Set(key, b, time.Duration(ttl)*time.Second)
	f.dirty.Store(key, true)
	go f.flush()
}

func (f *File) flush() {
	now := time.Now().Unix()
	f.rw.Lock()
	defer f.rw.Unlock()
	if now-f.flushAt > 60 {
		f.flushAt = now
		f.backend.Update(func(tx *bbolt.Tx) error {
			bk, err := tx.CreateBucketIfNotExists([]byte("dnscache"))
			if err != nil {
				return err
			}
			bboltGC(bk)
			f.dirty.Range(func(key, value any) bool {
				k, _ := key.(string)
				v, t, ok := f.store.GetWithExpiration(k)
				if ok {
					b, _ := v.([]byte)
					bboltBkSet(bk, k, b, t)
					f.dirty.Delete(key)
				}
				return true
			})
			return nil
		})
	}
}

type valueWithTime struct {
	Value []byte
	Time  time.Time
}

func bboltBkSet(bk *bbolt.Bucket, k string, value []byte, t time.Time) {
	v := valueWithTime{
		Value: value,
		Time:  t,
	}
	buf := new(bytes.Buffer)
	err := gob.NewEncoder(buf).Encode(v)
	if err != nil {
		return
	}
	bk.Put([]byte(k), buf.Bytes())
}

// bboltBkGet
func bboltBkGet(bk *bbolt.Bucket, k string) ([]byte, bool) {
	var v valueWithTime
	b := bk.Get([]byte(k))
	if b == nil {
		return nil, false
	}
	err := gob.NewDecoder(bytes.NewReader(b)).Decode(&v)
	if err != nil {
		return nil, false
	}
	if v.Time.Before(time.Now()) {
		bk.Delete([]byte(k))
		return nil, false
	}
	return v.Value, true
}

func bboltGet(db *bbolt.DB, k string) (body []byte, hit bool) {
	db.Update(func(tx *bbolt.Tx) error {
		bk := tx.Bucket([]byte("dnscache"))
		if bk == nil {
			return nil
		}
		b, ok := bboltBkGet(bk, k)
		if !ok {
			return nil
		}
		body = bytes.Clone(b)
		hit = true
		return nil
	})
	return
}

func bboltGC(bk *bbolt.Bucket) {
	keys := make(map[string]struct{})
	bk.ForEach(func(k, v []byte) error {
		var vt valueWithTime
		err := gob.NewDecoder(bytes.NewReader(v)).Decode(&vt)
		if err != nil {
			return nil
		}
		if vt.Time.Before(time.Now()) {
			keys[string(k)] = struct{}{}
			return nil
		}
		return nil
	})
	for k := range keys {
		bk.Delete([]byte(k))
	}
}
