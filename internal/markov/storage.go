package markov

import (
	"bytes"
	"encoding/gob"
	"strings"

	"github.com/dgraph-io/badger/v4"
)

type Storage struct {
	DB *badger.DB
}

func NewStorage(dir string) (*Storage, error) {
	opts := badger.DefaultOptions(dir)
	opts.Logger = nil

	db, err := badger.Open(opts)
	if err != nil {
		return nil, err
	}
	return &Storage{DB: db}, nil
}

func (s *Storage) Close() error {
	return s.DB.Close()
}

// Key format: "markov_chain:" + "token1\0token2\0..."
func makeKey(tokens []string) []byte {
	prefix := "markov_chain:"
	return []byte(prefix + strings.Join(tokens, "\x00"))
}

// AddObservation increments the count for nextToken given the context tokens
func (s *Storage) AddObservation(context []string, nextToken string) error {
	key := makeKey(context)

	return s.DB.Update(func(txn *badger.Txn) error {
		item, err := txn.Get(key)
		counts := make(map[string]int)

		if err == nil {
			err = item.Value(func(val []byte) error {
				dec := gob.NewDecoder(bytes.NewBuffer(val))
				return dec.Decode(&counts)
			})
			if err != nil {
				return err
			}
		} else if err != badger.ErrKeyNotFound {
			return err
		}

		counts[nextToken]++

		var buf bytes.Buffer
		enc := gob.NewEncoder(&buf)
		if err := enc.Encode(counts); err != nil {
			return err
		}

		return txn.Set(key, buf.Bytes())
	})
}

// GetNextOptions returns the possible next tokens and their counts for a given context
func (s *Storage) GetNextOptions(context []string) (map[string]int, error) {
	key := makeKey(context)
	counts := make(map[string]int)

	err := s.DB.View(func(txn *badger.Txn) error {
		item, err := txn.Get(key)
		if err != nil {
			return err
		}
		return item.Value(func(val []byte) error {
			dec := gob.NewDecoder(bytes.NewBuffer(val))
			return dec.Decode(&counts)
		})
	})

	return counts, err
}
