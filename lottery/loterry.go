package lottery

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sync/atomic"
	"time"
)

type LotteryIndex struct {
	Pos [6][10][]uint32
}

type LotteryStore struct {
	Dataset      [][6]byte
	Index        LotteryIndex
	UsedEpoch    []uint32
	CurrentEpoch uint32
}

var Lottery LotteryStore

func (s *LotteryStore) SearchAndClaim(pattern string, limit int) [][]byte {

	tickets := s.Search(pattern, limit)

	results := make([][]byte, 0, limit)

	current := atomic.LoadUint32(&s.CurrentEpoch)
	for index, _ := range tickets {
		last := atomic.LoadUint32(&s.UsedEpoch[index])
		if last == current {
			continue
		}

		if atomic.CompareAndSwapUint32(&s.UsedEpoch[index], last, current) {
			results = append(results, tickets[index][:])
		}

		if len(results) >= limit {
			break
		}
	}

	return results
}

func (s *LotteryStore) Search(pattern string, limit int) [][]byte {
	var resultIDs []uint32
	first := true

	for i := 0; i < 6; i++ {

		if pattern[i] == '*' {
			continue
		}

		// byte(48 - 57) - byte(48) = 0, 1, 2, 3, 4, 5, 6, 7, 8, 9
		d := pattern[i] - '0'
		posting := s.Index.Pos[i][d]

		if first {
			resultIDs = posting
			first = false
			continue
		}

		resultIDs = intersect(resultIDs, posting)

		if len(resultIDs) == 0 {
			break
		}
	}

	// wildcard ทั้งหมด
	if first {
		count := len(s.Dataset)
		if count > limit {
			count = limit
		}
		resultIDs = make([]uint32, count)
		for i := 0; i < count; i++ {
			resultIDs[i] = uint32(i)
		}
	}

	// map id → lottery
	results := make([][]byte, 0, len(resultIDs))

	for _, id := range resultIDs {
		num := s.Dataset[id]
		results = append(results, num[:])
	}

	return results
}

func (s *LotteryStore) Release() uint32 {
	atomic.AddUint32(&s.CurrentEpoch, 1)

	return s.CurrentEpoch
}

func intersect(a, b []uint32) []uint32 {
	i, j := 0, 0
	res := make([]uint32, 0)

	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			res = append(res, a[i])
			i++
			j++
		} else if a[i] < b[j] {
			i++
		} else {
			j++
		}
	}

	return res
}

func InitDataset() {
	res, err := loadLottery("data/lottery_dataset.txt")
	if err != nil {
		panic(err)
	}

	Lottery = *res
}

func loadLottery(path string) (*LotteryStore, error) {

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	store := &LotteryStore{
		Dataset:      make([][6]byte, 0, 1_000_000),
		UsedEpoch:    make([]uint32, 1_000_000),
		CurrentEpoch: 1,
	}

	scanner := bufio.NewScanner(file)

	var id uint32 = 0

	for scanner.Scan() {

		line := scanner.Text()
		if len(line) != 6 {
			continue
		}

		var num [6]byte
		copy(num[:], line)

		// save dataset
		store.Dataset = append(store.Dataset, num)
		store.UsedEpoch = append(store.UsedEpoch, 0)

		// build inverted index
		for i := 0; i < 6; i++ {
			d := num[i] - '0'
			store.Index.Pos[i][d] =
				append(store.Index.Pos[i][d], id)
		}

		id++
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return store, nil
}

func generateLottery() {
	rand.Seed(time.Now().UnixNano())

	file, err := os.Create("lottery_dataset.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	for i := 0; i < 1_000_000; i++ {
		n := rand.Intn(1_000_000)
		line := fmt.Sprintf("%06d\n", n)

		_, err := writer.WriteString(line)
		if err != nil {
			panic(err)
		}
	}

	writer.Flush()

	fmt.Println("random dataset generated")
}
