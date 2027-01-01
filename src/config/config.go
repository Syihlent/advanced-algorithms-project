package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

type Config struct {
	DataDir  string         `json:"data_dir"`
	Block    BlockConfig    `json:"block"`
	WAL      WALConfig      `json:"wal"`
	Memtable MemtableConfig `json:"memtable"`
	SSTable  SSTableConfig  `json:"sstable"`
	Cache    CacheConfig    `json:"cache"`
	Rate     RateConfig     `json:"rate_limit"`
}

type BlockConfig struct {
	SizeKB      int `json:"size_kb"` // 4, 8 or 16
	CacheBlocks int `json:"cache_blocks"`
}

type WALConfig struct {
	SegmentBlocks int `json:"segment_blocks"`
}

type MemtableConfig struct {
	Type        string `json:"type"`  // hashmap, skiplist or btree
	Limit       string `json:"limit"` // limit elements or kb
	MaxElements int    `json:"max_elements"`
	MaxSizeKB   int    `json:"max_size_kb"`
	Instances   int    `json:"instances"`
	SkipListMax int    `json:"skiplist_max_level"`
	BTreeDegree int    `json:"btree_min_degree"`
}

type SSTableConfig struct {
	SummarySparsity int     `json:"summary_sparsity"`
	BloomFPRate     float64 `json:"bloom_false_positive_rate"`
}

type CacheConfig struct {
	Capacity int `json:"capacity"`
}

type RateConfig struct {
	Tokens          int `json:"tokens"`
	IntervalSeconds int `json:"interval_seconds"`
}

func Default() Config {
	return Config{
		DataDir:  "data",
		Block:    BlockConfig{SizeKB: 4, CacheBlocks: 128},
		WAL:      WALConfig{SegmentBlocks: 16},
		Memtable: MemtableConfig{Type: "hashmap", Limit: "elements", MaxElements: 100, MaxSizeKB: 64, Instances: 3, SkipListMax: 16, BTreeDegree: 8},
		SSTable:  SSTableConfig{SummarySparsity: 5, BloomFPRate: 0.01},
		Cache:    CacheConfig{Capacity: 100},
		Rate:     RateConfig{Tokens: 20, IntervalSeconds: 10},
	}
}

func Load(path string) (Config, error) {
	cfg := Default()
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("Configuration not valid: %w", err)
	}

	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	checks := []struct {
		ok  bool
		msg string
	}{
		{c.DataDir != "", "data_dir must not be empty"},
		{c.Block.SizeKB == 4 || c.Block.SizeKB == 8 || c.Block.SizeKB == 16, "block.size_kb must be 4, 8 or 16"},
		{c.Block.CacheBlocks >= 0, "block.cache_blocks must be >= 0"},
		{c.WAL.SegmentBlocks > 0, "wal.segment_blocks must be > 0"},
		{c.Memtable.Type == "hashmap" || c.Memtable.Type == "skiplist" || c.Memtable.Type == "btree", "memtable.type must be hashmap, skiplist or btree"},
		{c.Memtable.Limit == "elements" || c.Memtable.Limit == "kb", "memtable.limit must be elements or kb"},
		{c.Memtable.MaxElements > 0 && c.Memtable.MaxSizeKB > 0, "memtable.max_elements and memtable.max_size_kb must both be > 0"},
		{c.Memtable.Instances > 0, "memtable.instances must be > 0"},
		{c.Memtable.SkipListMax > 0 && c.Memtable.SkipListMax <= 32, "skiplist_max_level must be [1-32] (inclusive)"},
		{c.Memtable.BTreeDegree >= 2, "btree_min_degree must be >= 2"},
		{c.SSTable.SummarySparsity > 0, "summary_sparsity must be > 0"},
		{c.SSTable.BloomFPRate > 0 && c.SSTable.BloomFPRate < 1, "bloom_false_positive_rate must be between 0 and 1"},
		{c.Cache.Capacity >= 0, "cache.capacity must be >= 0"},
		{c.Rate.Tokens > 0 && c.Rate.IntervalSeconds > 0, "rate_limit parameters (tokens, interval_seconds) must be > 0"},
	}

	for _, ch := range checks {
		if !ch.ok {
			return errors.New("configuration: " + ch.msg)
		}
	}

	return nil
}
