package snowflake

import (
	"errors"
	"strconv"
	"sync"
	"time"
)

// Snowflake 雪花结构体
var Sf *Snowflake

type Snowflake struct {
	mu        sync.Mutex
	timestamp int64 // 上一次时间戳
	workerID  int64 // 机器ID
	seq       int64 // 序列号

	// 常量配置
	epoch        int64 // 基准时间戳(毫秒)
	workerIDBits int64 // 机器ID位数
	seqBits      int64 // 序列号位数

	maxWorkerID int64
	maxSeq      int64

	timestampShift int64
	workerIDShift  int64
}

// NewSnowflake 创建雪花生成器
// workerID: 0 ~ 1023
func NewSnowflake(workerID int64) (*Snowflake, error) {
	const (
		epoch        = 1609459200000 // 2021-01-01 00:00:00 基准时间
		workerIDBits = 10
		seqBits      = 12
	)
	var maxWorkerID int64
	maxWorkerID = (1 << workerIDBits) - 1
	if workerID < 0 || workerID > maxWorkerID {
		return nil, errors.New("workerID out of range [0,1023]")
	}

	return &Snowflake{
		workerID:       workerID,
		epoch:          epoch,
		workerIDBits:   workerIDBits,
		seqBits:        seqBits,
		maxWorkerID:    maxWorkerID,
		maxSeq:         (1 << seqBits) - 1,
		timestampShift: workerIDBits + seqBits,
		workerIDShift:  seqBits,
	}, nil
}

// NowMilli 获取当前毫秒时间戳
func (s *Snowflake) NowMilli() int64 {
	return time.Now().UnixMilli()
}

// NextID 生成唯一ID
func (s *Snowflake) NextID() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.NowMilli()
	// 时钟回拨，直接报错
	if now < s.timestamp {
		return "0", errors.New("clock moved backwards, cannot generate id")
	}

	// 同一毫秒
	if now == s.timestamp {
		s.seq++
		// 序列号耗尽，等待下一毫秒
		if s.seq > s.maxSeq {
			for now <= s.timestamp {
				now = s.NowMilli()
			}
			s.seq = 0
		}
	} else {
		// 新毫秒，序列号重置
		s.seq = 0
	}

	s.timestamp = now

	id := (now-s.epoch)<<s.timestampShift |
		(s.workerID << s.workerIDShift) |
		s.seq

	idStr := strconv.FormatInt(id, 10)
	return idStr, nil
}

func Init() {
	var err error
	Sf, err = NewSnowflake(1)
	if err != nil {
		panic(err)
	}

}
